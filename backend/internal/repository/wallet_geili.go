package repository

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"strconv"

	"entgo.io/ent/dialect"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *userRepository) IsWalletMigrated(ctx context.Context, userID int64) (bool, error) {
	if r == nil || userID <= 0 {
		return false, nil
	}
	if r.client != nil && r.client.Driver() != nil && r.client.Driver().Dialect() != dialect.Postgres {
		return false, nil
	}
	exec := txAwareSQLExecutor(ctx, r.sql, r.client)
	if exec == nil {
		return false, nil
	}
	rows, err := exec.QueryContext(ctx, `SELECT geili_wallet_flow IS NOT NULL FROM users WHERE id = $1 AND deleted_at IS NULL`, userID)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, rows.Err()
	}
	var migrated bool
	if err := rows.Scan(&migrated); err != nil {
		return false, err
	}
	return migrated, rows.Err()
}

// lookupCommittedWalletFlowGeili returns the wallet flow ID and true ONLY when
// the user's wallet handoff is permanently committed (phase='done'). A transient
// 'reserved' flow returns done=false so callers retry until commit or release.
func lookupCommittedWalletFlowGeili(ctx context.Context, db *sql.DB, userID int64) (string, bool, error) {
	if db == nil || userID <= 0 {
		return "", false, nil
	}
	var flowID string
	err := db.QueryRowContext(ctx, `
		SELECT u.geili_wallet_flow
		FROM users u
		JOIN geili_wallet_flows f ON f.id = u.geili_wallet_flow
		WHERE u.id = $1 AND u.deleted_at IS NULL AND f.phase = 'done'
	`, userID).Scan(&flowID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return flowID, true, nil
}

func lookupCommittedWalletFlowTxGeili(ctx context.Context, tx *sql.Tx, userID int64) (string, bool, error) {
	if tx == nil || userID <= 0 {
		return "", false, nil
	}
	var flowID string
	err := tx.QueryRowContext(ctx, `
		SELECT u.geili_wallet_flow
		FROM users u
		JOIN geili_wallet_flows f ON f.id = u.geili_wallet_flow
		WHERE u.id = $1 AND u.deleted_at IS NULL AND f.phase = 'done'
		FOR SHARE OF u, f
	`, userID).Scan(&flowID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return flowID, true, nil
}

func (r *userRepository) WalletHandoff(ctx context.Context, c service.WalletCommand) (service.WalletResult, error) {
	var out service.WalletResult
	db, ok := r.sql.(*sql.DB)
	if !ok {
		return out, errors.New("wallet requires transactional storage")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	err = walletTransition(ctx, tx, c, &out)
	if errors.Is(err, sql.ErrNoRows) {
		err = service.ErrWalletConflict
	}
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}

func walletAffiliateAndActivity(ctx context.Context, tx *sql.Tx, userID int64) (inviterID int64, affTotal string, hasAff bool, active bool, err error) {
	affTotal = "0.00000000"
	var affRowFound bool
	err = tx.QueryRowContext(ctx, `
SELECT COALESCE(inviter_id, 0),
       (aff_quota + aff_frozen_quota)::text,
       (aff_quota + aff_frozen_quota) > 0
FROM user_affiliates
WHERE user_id = $1
FOR UPDATE`, userID).Scan(&inviterID, &affTotal, &hasAff)
	if err == nil {
		affRowFound = true
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, false, err
	}
	_ = affRowFound
	if err = tx.QueryRowContext(ctx, `
SELECT EXISTS(SELECT 1 FROM usage_logs WHERE user_id = $1 LIMIT 1)
    OR EXISTS(SELECT 1 FROM payment_orders WHERE user_id = $1 AND status = 'COMPLETED' LIMIT 1)
    OR EXISTS(SELECT 1 FROM redeem_codes WHERE used_by = $1 LIMIT 1)
    OR EXISTS(SELECT 1 FROM user_subscriptions WHERE user_id = $1 LIMIT 1)
    OR EXISTS(SELECT 1 FROM user_affiliate_ledger WHERE user_id = $1 LIMIT 1)`, userID).Scan(&active); err != nil {
		return 0, "", false, false, err
	}
	if hasAff {
		active = true
	}
	return inviterID, affTotal, hasAff, active, nil
}

func walletTransition(ctx context.Context, tx *sql.Tx, c service.WalletCommand, out *service.WalletResult) error {
	conflict := service.ErrWalletConflict
	if c.Action == "open" {
		if len(c.Challenge) != 43 || len(c.Target) > 120 || len(c.TargetBalance) > 64 {
			return conflict
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM geili_wallet_flows WHERE expires_at < now()-interval '1 day' AND phase IN ('open','issued','redeemed','released')`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO geili_wallet_flows(id,challenge,target,target_balance,expires_at) VALUES($1,$2,$3,$4,now()+interval '10 minutes')`, c.Flow, c.Challenge, c.Target, c.TargetBalance)
		return err
	}
	var phase, challenge, tag, hash string
	var valid, codeValid, hasAffStored bool
	err := tx.QueryRowContext(ctx, `SELECT phase,challenge,target,target_balance,expires_at>now(),coalesce(code_expires>now(),false),coalesce(code_hash,''),coalesce(user_id,0),coalesce(amount::text,''),coalesce(aff_amount::text,'0.00000000'),coalesce(aff_amount,0)>0,coalesce(inviter_id,0),coalesce(source_active,false),coalesce(identity_tag,'') FROM geili_wallet_flows WHERE id=$1 FOR UPDATE`, c.Flow).
		Scan(&phase, &challenge, &out.Target, &out.TargetBalance, &valid, &codeValid, &hash, &out.Source, &out.Amount, &out.AffAmount, &hasAffStored, &out.InviterID, &out.Active, &tag)
	if err != nil {
		return err
	}
	// Terminal transitions can be retried, including after a receiver crash.
	switch c.Action {
	case "release":
		if phase == "released" {
			return nil
		}
		if phase != "reserved" {
			return conflict
		}
		res, e := tx.ExecContext(ctx, `UPDATE users SET geili_wallet_flow=NULL, balance=$1, updated_at=now() WHERE id=$2 AND geili_wallet_flow=$3`, out.Amount, out.Source, c.Flow)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return conflict
		}
		if hasAffStored {
			if _, err = tx.ExecContext(ctx, `UPDATE user_affiliates SET aff_quota = aff_quota + CAST($1 AS decimal(20,8)), updated_at=now() WHERE user_id=$2`, out.AffAmount, out.Source); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='released',updated_at=now() WHERE id=$1`, c.Flow)
		return err
	case "commit":
		if phase == "done" {
			return nil
		}
		if phase != "reserved" {
			return conflict
		}
		// Retire pre-transfer secrets, including the original subscription keys.
		// The account itself remains active for replacement subscription keys.
		if _, err = tx.ExecContext(ctx, `UPDATE api_keys SET status='disabled',geili_retired=true,updated_at=now() WHERE user_id=$1 AND deleted_at IS NULL`, out.Source); err != nil {
			return err
		}
		if hasAffStored {
			if _, err = tx.ExecContext(ctx, `
INSERT INTO user_affiliate_ledger (
    user_id, action, amount, source_user_id,
    balance_after, aff_quota_after, aff_frozen_quota_after, aff_history_quota_after,
    created_at, updated_at
)
SELECT u.id, 'migrate', CAST($2 AS decimal(20,8)), NULL,
       u.balance, ua.aff_quota, ua.aff_frozen_quota, ua.aff_history_quota,
       now(), now()
FROM users u
JOIN user_affiliates ua ON ua.user_id = u.id
WHERE u.id = $1`, out.Source, out.AffAmount); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='done',updated_at=now() WHERE id=$1`, c.Flow)
		return err
	case "reserve":
		if phase == "reserved" || phase == "done" {
			return nil
		}
		if phase != "redeemed" {
			return conflict
		}
	case "exchange":
		if phase != "issued" || !codeValid || len(c.Code) != 43 || len(c.Verifier) != 43 ||
			subtle.ConstantTimeCompare([]byte(hash), []byte(service.WalletDigest(c.Code))) != 1 ||
			subtle.ConstantTimeCompare([]byte(challenge), []byte(service.WalletDigest(c.Verifier))) != 1 {
			return conflict
		}
	case "preview", "approve":
		if phase != "open" || c.UserID <= 0 {
			return conflict
		}
		out.Source = c.UserID
	default:
		return conflict
	}
	if !valid {
		return conflict
	}
	var amount, identity string
	err = tx.QueryRowContext(ctx, `SELECT email,balance::text,encode(sha256(convert_to(
    concat_ws('|', email, password_hash, totp_enabled, extract(epoch FROM totp_enabled_at), totp_secret_encrypted), 'UTF8')), 'hex')
 FROM users WHERE id=$1 AND role='user' AND status='active' AND deleted_at IS NULL
 AND geili_wallet_flow IS NULL AND coalesce(frozen_balance,0)=0 FOR UPDATE`, out.Source).Scan(&out.Email, &amount, &identity)
	if err != nil {
		return err
	}
	inviterID, affTotal, hasAff, active, err := walletAffiliateAndActivity(ctx, tx, out.Source)
	if err != nil {
		return err
	}
	if phase == "open" {
		out.Amount = amount
		out.AffAmount = affTotal
		out.InviterID = inviterID
		out.Active = active
		out.Proof = service.WalletDigest(c.Flow + "|" + strconv.FormatInt(out.Source, 10) + "|" + identity + "|" + amount + "|" + affTotal)
		if c.Action == "preview" {
			return nil
		}
		if subtle.ConstantTimeCompare([]byte(out.Proof), []byte(c.Proof)) != 1 {
			return conflict
		}
		var code [32]byte
		if _, err = rand.Read(code[:]); err != nil {
			return err
		}
		out.Code = base64.RawURLEncoding.EncodeToString(code[:])
		_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='issued',user_id=$2,amount=$3,aff_amount=$4,inviter_id=$5,source_active=$6,identity_tag=$7,code_hash=$8,code_expires=now()+interval '90 seconds',updated_at=now() WHERE id=$1`,
			c.Flow, out.Source, amount, affTotal, inviterID, active, identity, service.WalletDigest(out.Code))
		return err
	}
	if amount != out.Amount || affTotal != out.AffAmount || tag != identity {
		return conflict
	}
	if c.Action == "exchange" {
		out.InviterID = inviterID
		out.Active = active
		_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='redeemed',inviter_id=$2,source_active=$3,code_hash=NULL,updated_at=now() WHERE id=$1`, c.Flow, inviterID, active)
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET balance=0,geili_wallet_flow=$1,updated_at=now() WHERE id=$2`, c.Flow, out.Source)
	if err != nil {
		return err
	}
	if hasAff {
		// Clear both available and frozen affiliate balances and clear frozen_until
		// on ledger entries so the background thaw job can never double-credit them.
		if _, err = tx.ExecContext(ctx, `UPDATE user_affiliates SET aff_quota=0,aff_frozen_quota=0,updated_at=now() WHERE user_id=$1`, out.Source); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE user_affiliate_ledger SET frozen_until=NULL,updated_at=now() WHERE user_id=$1 AND frozen_until IS NOT NULL`, out.Source); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='reserved',updated_at=now() WHERE id=$1`, c.Flow)
	return err
}
