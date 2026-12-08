package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type stubAsyncImageStorage struct {
	mu          sync.Mutex
	saveErr     error
	onSave      func()
	savedObject []string
}

func (s *stubAsyncImageStorage) Save(_ context.Context, key, _ string, _ []byte) (string, error) {
	if s.onSave != nil {
		s.onSave()
	}
	if s.saveErr != nil {
		return "", s.saveErr
	}
	s.mu.Lock()
	s.savedObject = append(s.savedObject, key)
	s.mu.Unlock()
	return "https://r2.example.test/" + key, nil
}

type failingOnCompleteTaskStore struct {
	mu           sync.RWMutex
	tasks        map[string]*service.ImageTaskRecord
	failComplete bool
}

func (s *failingOnCompleteTaskStore) Save(_ context.Context, task *service.ImageTaskRecord, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failComplete && task.Status == service.ImageTaskStatusCompleted {
		return errors.New("redis unavailable")
	}
	cp := *task
	cp.Result = append(json.RawMessage(nil), task.Result...)
	cp.Error = append(json.RawMessage(nil), task.Error...)
	s.tasks[task.ID] = &cp
	return nil
}

func (s *failingOnCompleteTaskStore) Get(_ context.Context, id string) (*service.ImageTaskRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task := s.tasks[id]
	if task == nil {
		return nil, service.ErrImageTaskNotFound
	}
	cp := *task
	cp.Result = append(json.RawMessage(nil), task.Result...)
	cp.Error = append(json.RawMessage(nil), task.Error...)
	return &cp, nil
}

type trackingInflightCache struct {
	service.BillingCache
	mu       sync.Mutex
	reserved int
	released int
	balance  float64
}

func (c *trackingInflightCache) GetUserBalance(context.Context, int64) (float64, error) {
	return c.balance, nil
}
func (c *trackingInflightCache) SetUserBalance(context.Context, int64, float64) error    { return nil }
func (c *trackingInflightCache) DeductUserBalance(context.Context, int64, float64) error { return nil }
func (c *trackingInflightCache) InvalidateUserBalance(context.Context, int64) error      { return nil }
func (c *trackingInflightCache) GetSubscriptionCache(context.Context, int64, int64) (*service.SubscriptionCacheData, error) {
	return nil, nil
}
func (c *trackingInflightCache) SetSubscriptionCache(context.Context, int64, int64, *service.SubscriptionCacheData) error {
	return nil
}
func (c *trackingInflightCache) UpdateSubscriptionUsage(context.Context, int64, int64, float64) error {
	return nil
}
func (c *trackingInflightCache) InvalidateSubscriptionCache(context.Context, int64, int64) error {
	return nil
}
func (c *trackingInflightCache) ReserveInflightBalance(_ context.Context, _ int64, _ string, _, _ float64, _ time.Duration) (bool, float64, error) {
	c.mu.Lock()
	c.reserved++
	c.mu.Unlock()
	return true, 0, nil
}
func (c *trackingInflightCache) ReleaseInflightBalance(_ context.Context, _ int64, _ string) error {
	c.mu.Lock()
	c.released++
	c.mu.Unlock()
	return nil
}
func (c *trackingInflightCache) counts() (reserved, released int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reserved, c.released
}

type fixedInflightEstimator struct{ cost float64 }

func (e fixedInflightEstimator) EstimateInflightReservation(context.Context, *service.APIKey, service.InflightEstimateRequest) (float64, bool) {
	return e.cost, true
}

func newAsyncBillingTestRouter(h *AsyncImageHandler) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		groupID := int64(34)
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
			ID:      7818,
			UserID:  4974,
			GroupID: &groupID,
			User:    &service.User{ID: 4974, Balance: 10},
			Group:   &service.Group{ID: groupID, Platform: service.PlatformOpenAI, AllowImageGeneration: true},
		})
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 4974})
		c.Next()
	})
	router.POST("/v1/images/generations/async", h.Submit)
	return router
}

func newInflightBillingCache(t *testing.T, cache *trackingInflightCache) *service.BillingCacheService {
	t.Helper()
	cfg := &config.Config{}
	cfg.Billing.InflightReservation.Enabled = true
	svc := service.NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(svc.Stop)
	return svc
}

func testAsyncPNGPayload() string {
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	return `{"created":1796643245,"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString(pngBytes) + `"}]}`
}

func TestAsyncImageDeferredBillingGeili(t *testing.T) {
	gin.SetMode(gin.TestMode)
	owner := service.ImageTaskOwner{UserID: 4974, APIKeyID: 7818}

	t.Run("offload_succeeds_commits_billing_after_upload_and_releases_inflight", func(t *testing.T) {
		inflightCache := &trackingInflightCache{balance: 10}
		billingCache := newInflightBillingCache(t, inflightCache)

		var billingCalls atomic.Int64
		var billingCallsDuringUpload atomic.Int64
		var releasedDuringUpload atomic.Int64
		billingDone := make(chan struct{})

		storage := &stubAsyncImageStorage{
			onSave: func() {
				billingCallsDuringUpload.Store(billingCalls.Load())
				_, rel := inflightCache.counts()
				releasedDuringUpload.Store(int64(rel))
			},
		}
		store := &failingOnCompleteTaskStore{tasks: map[string]*service.ImageTaskRecord{}}
		uploader := service.NewImageResultUploader(storage, "images/", 1024, nil)
		tasks := service.NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
		openAI := &OpenAIGatewayHandler{}
		h := &AsyncImageHandler{tasks: tasks, openAI: openAI}
		h.execute = func(_ string, c *gin.Context) {
			apiKey, _ := middleware2.GetAPIKeyFromContext(c)
			done, err := reserveInflightBalance(c, billingCache, fixedInflightEstimator{cost: 0.042}, apiKey, nil, service.InflightEstimateRequest{Model: "gpt-image-2.6-flare", Kind: service.InflightEstimateImage, Units: 1})
			require.NoError(t, err)
			defer done()

			c.Data(http.StatusOK, "application/json", []byte(testAsyncPNGPayload()))
			openAI.submitMandatoryUsageRecordTask(c.Request.Context(), func(context.Context) {
				billingCalls.Add(1)
				close(billingDone)
			})
		}

		router := newAsyncBillingTestRouter(h)
		req := httptest.NewRequest(http.MethodPost, "/v1/images/generations/async", strings.NewReader(`{"model":"gpt-image-2.6-flare","prompt":"cat"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusAccepted, w.Code)

		var accepted struct {
			TaskID string `json:"task_id"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &accepted))

		select {
		case <-billingDone:
		case <-time.After(2 * time.Second):
			t.Fatal("expected deferred billing to commit after upload succeeded")
		}
		require.Equal(t, int64(0), billingCallsDuringUpload.Load(), "billing must not run before R2 upload finishes")
		require.Equal(t, int64(0), releasedDuringUpload.Load(), "inflight reservation must remain held while R2 upload runs")
		require.Equal(t, int64(1), billingCalls.Load())

		require.Eventually(t, func() bool {
			reserved, released := inflightCache.counts()
			return reserved == 1 && released == 1
		}, time.Second, 10*time.Millisecond, "inflight reservation must release after billing finishes")

		got, err := tasks.Get(context.Background(), owner, accepted.TaskID)
		require.NoError(t, err)
		require.Equal(t, service.ImageTaskStatusCompleted, got.Status)
		require.Contains(t, got.ImageURL, "https://r2.example.test/images/"+accepted.TaskID)
	})

	t.Run("offload_fails_skips_billing_and_releases_inflight", func(t *testing.T) {
		inflightCache := &trackingInflightCache{balance: 10}
		billingCache := newInflightBillingCache(t, inflightCache)

		var billingCalls atomic.Int64
		storage := &stubAsyncImageStorage{saveErr: errors.New("InvalidAccessKeyId")}
		store := &failingOnCompleteTaskStore{tasks: map[string]*service.ImageTaskRecord{}}
		uploader := service.NewImageResultUploader(storage, "images/", 1024, nil)
		tasks := service.NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
		openAI := &OpenAIGatewayHandler{}
		h := &AsyncImageHandler{tasks: tasks, openAI: openAI}
		h.execute = func(_ string, c *gin.Context) {
			apiKey, _ := middleware2.GetAPIKeyFromContext(c)
			done, err := reserveInflightBalance(c, billingCache, fixedInflightEstimator{cost: 0.042}, apiKey, nil, service.InflightEstimateRequest{Model: "gpt-image-2.6-flare", Kind: service.InflightEstimateImage, Units: 1})
			require.NoError(t, err)
			defer done()

			c.Data(http.StatusOK, "application/json", []byte(testAsyncPNGPayload()))
			openAI.submitMandatoryUsageRecordTask(c.Request.Context(), func(context.Context) {
				billingCalls.Add(1)
			})
		}

		router := newAsyncBillingTestRouter(h)
		req := httptest.NewRequest(http.MethodPost, "/v1/images/generations/async", strings.NewReader(`{"model":"gpt-image-2.6-flare","prompt":"cat"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusAccepted, w.Code)

		var accepted struct {
			TaskID string `json:"task_id"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &accepted))

		require.Eventually(t, func() bool {
			got, err := tasks.Get(context.Background(), owner, accepted.TaskID)
			return err == nil && got.Status == service.ImageTaskStatusFailed
		}, 2*time.Second, 10*time.Millisecond)

		require.Eventually(t, func() bool {
			reserved, released := inflightCache.counts()
			return reserved == 1 && released == 1
		}, time.Second, 10*time.Millisecond, "inflight reservation must be released when offload fails")

		got, err := tasks.Get(context.Background(), owner, accepted.TaskID)
		require.NoError(t, err)
		require.Equal(t, service.ImageTaskStatusFailed, got.Status)
		require.Contains(t, string(got.Error), "failed to store generated image to object storage")
		require.Equal(t, int64(0), billingCalls.Load(), "failed R2 offload must never charge the user")
	})

	t.Run("durable_settlement_path_skips_billing_on_offload_failure_and_commits_on_success", func(t *testing.T) {
		_, durableOpenAI := durableHandlerServices()
		for _, failOffload := range []bool{true, false} {
			name := "offload_ok"
			if failOffload {
				name = "offload_fail"
			}
			t.Run(name, func(t *testing.T) {
				var billingCalls atomic.Int64
				var saveErr error
				if failOffload {
					saveErr = errors.New("r2 down")
				}
				storage := &stubAsyncImageStorage{saveErr: saveErr}
				store := &failingOnCompleteTaskStore{tasks: map[string]*service.ImageTaskRecord{}}
				uploader := service.NewImageResultUploader(storage, "images/", 1024, nil)
				tasks := service.NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
				openAI := &OpenAIGatewayHandler{gatewayService: durableOpenAI}
				h := &AsyncImageHandler{tasks: tasks, openAI: openAI}
				h.execute = func(_ string, c *gin.Context) {
					c.Data(http.StatusOK, "application/json", []byte(testAsyncPNGPayload()))
					openAI.submitMandatoryUsageRecordTask(c.Request.Context(), func(context.Context) {
						billingCalls.Add(1)
					})
				}

				router := newAsyncBillingTestRouter(h)
				req := httptest.NewRequest(http.MethodPost, "/v1/images/generations/async", strings.NewReader(`{"model":"gpt-image-2.6-flare","prompt":"cat"}`))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				require.Equal(t, http.StatusAccepted, w.Code)

				var accepted struct {
					TaskID string `json:"task_id"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &accepted))

				wantStatus := service.ImageTaskStatusCompleted
				wantCalls := int64(1)
				if failOffload {
					wantStatus = service.ImageTaskStatusFailed
					wantCalls = 0
				}
				require.Eventually(t, func() bool {
					got, err := tasks.Get(context.Background(), owner, accepted.TaskID)
					return err == nil && got.Status == wantStatus && billingCalls.Load() == wantCalls
				}, 2*time.Second, 10*time.Millisecond)
				if failOffload {
					time.Sleep(50 * time.Millisecond)
					require.Equal(t, int64(0), billingCalls.Load())
				}
			})
		}
	})

	t.Run("invalid_json_or_store_save_error_skips_billing_and_releases_inflight", func(t *testing.T) {
		for _, mode := range []string{"invalid_json", "store_save_fail"} {
			t.Run(mode, func(t *testing.T) {
				inflightCache := &trackingInflightCache{balance: 10}
				billingCache := newInflightBillingCache(t, inflightCache)
				var billingCalls atomic.Int64

				store := &failingOnCompleteTaskStore{
					tasks:        map[string]*service.ImageTaskRecord{},
					failComplete: mode == "store_save_fail",
				}
				uploader := service.NewImageResultUploader(&stubAsyncImageStorage{}, "images/", 1024, nil)
				tasks := service.NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
				openAI := &OpenAIGatewayHandler{}
				h := &AsyncImageHandler{tasks: tasks, openAI: openAI}
				h.execute = func(_ string, c *gin.Context) {
					apiKey, _ := middleware2.GetAPIKeyFromContext(c)
					done, err := reserveInflightBalance(c, billingCache, fixedInflightEstimator{cost: 0.042}, apiKey, nil, service.InflightEstimateRequest{Model: "gpt-image-2.6-flare", Kind: service.InflightEstimateImage, Units: 1})
					require.NoError(t, err)
					defer done()

					if mode == "invalid_json" {
						c.Data(http.StatusOK, "application/json", []byte(`{"broken":`))
					} else {
						c.Data(http.StatusOK, "application/json", []byte(testAsyncPNGPayload()))
					}
					openAI.submitMandatoryUsageRecordTask(c.Request.Context(), func(context.Context) {
						billingCalls.Add(1)
					})
				}

				router := newAsyncBillingTestRouter(h)
				req := httptest.NewRequest(http.MethodPost, "/v1/images/generations/async", strings.NewReader(`{"model":"gpt-image-2.6-flare","prompt":"cat"}`))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				require.Equal(t, http.StatusAccepted, w.Code)

				require.Eventually(t, func() bool {
					reserved, released := inflightCache.counts()
					return reserved == 1 && released == 1
				}, 2*time.Second, 10*time.Millisecond)
				require.Equal(t, int64(0), billingCalls.Load())
			})
		}
	})

	t.Run("sync_request_without_deferred_context_bills_immediately", func(t *testing.T) {
		var billingCalls atomic.Int64
		openAI := &OpenAIGatewayHandler{}
		openAI.submitMandatoryUsageRecordTask(context.Background(), func(context.Context) {
			billingCalls.Add(1)
		})
		require.Equal(t, int64(1), billingCalls.Load())
	})

	t.Run("grok_image_submitOpenAIUsageRecordTask_also_defers_until_offload", func(t *testing.T) {
		var billingCalls atomic.Int64
		storage := &stubAsyncImageStorage{saveErr: errors.New("r2 failed")}
		store := &failingOnCompleteTaskStore{tasks: map[string]*service.ImageTaskRecord{}}
		uploader := service.NewImageResultUploader(storage, "images/", 1024, nil)
		tasks := service.NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
		openAI := &OpenAIGatewayHandler{}
		h := &AsyncImageHandler{tasks: tasks, openAI: openAI}
		h.execute = func(_ string, c *gin.Context) {
			c.Data(http.StatusOK, "application/json", []byte(testAsyncPNGPayload()))
			openAI.submitOpenAIUsageRecordTask(c.Request.Context(), &service.OpenAIForwardResult{ImageCount: 1}, func(context.Context) {
				billingCalls.Add(1)
			})
		}

		router := newAsyncBillingTestRouter(h)
		req := httptest.NewRequest(http.MethodPost, "/v1/images/generations/async", strings.NewReader(`{"model":"grok-imagine-image","prompt":"cat"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusAccepted, w.Code)

		var accepted struct {
			TaskID string `json:"task_id"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &accepted))

		require.Eventually(t, func() bool {
			got, err := tasks.Get(context.Background(), owner, accepted.TaskID)
			return err == nil && got.Status == service.ImageTaskStatusFailed
		}, 2*time.Second, 10*time.Millisecond)
		require.Equal(t, int64(0), billingCalls.Load())
	})
}
