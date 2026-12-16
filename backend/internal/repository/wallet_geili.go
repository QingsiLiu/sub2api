package repository

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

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
	var valid, codeValid bool
	err := tx.QueryRowContext(ctx, `SELECT phase,challenge,target,target_balance,expires_at>now(),coalesce(code_expires>now(),false),coalesce(code_hash,''),coalesce(user_id,0),coalesce(amount::text,''),coalesce(identity_tag,'') FROM geili_wallet_flows WHERE id=$1 FOR UPDATE`, c.Flow).Scan(&phase, &challenge, &out.Target, &out.TargetBalance, &valid, &codeValid, &hash, &out.Source, &out.Amount, &tag)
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
	if phase == "open" {
		out.Amount = amount
		out.Proof = service.WalletDigest(c.Flow + "|" + strconv.FormatInt(out.Source, 10) + "|" + identity + "|" + amount)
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
		_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='issued',user_id=$2,amount=$3,identity_tag=$4,code_hash=$5,code_expires=now()+interval '90 seconds',updated_at=now() WHERE id=$1`, c.Flow, out.Source, amount, identity, service.WalletDigest(out.Code))
		return err
	}
	if amount != out.Amount || tag != identity {
		return conflict
	}
	if c.Action == "exchange" {
		_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='redeemed',code_hash=NULL,updated_at=now() WHERE id=$1`, c.Flow)
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET balance=0,geili_wallet_flow=$1,updated_at=now() WHERE id=$2`, c.Flow, out.Source)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE geili_wallet_flows SET phase='reserved',updated_at=now() WHERE id=$1`, c.Flow)
	return err
}
