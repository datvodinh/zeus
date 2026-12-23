package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/rpc"
)

// Device is a device-code sign-in waiting for the person.
type Device = harness.Device

// DeviceTTL is how long ChatGPT keeps a device code.
const DeviceTTL = 15 * time.Minute

// SignedIn reports whether the Codex home at home has a ChatGPT sign-in.
func SignedIn(ctx context.Context, bin, home string) (bool, error) {
	srv, err := launch(ctx, &harness.Spec{Binary: bin, HomeDir: home}, nil, nil)
	if err != nil {
		return false, err
	}
	defer srv.kill()
	var acc account
	if err := srv.c.Call(ctx, "account/read", map[string]any{"refreshToken": false}, &acc); err != nil {
		return false, srv.why(err)
	}
	return acc.signedIn(), nil
}

// DeviceLogin signs the Codex home at home in to ChatGPT with a device code. onCode gets the code to show; the call
// returns when the person finished, the code expired or ctx ended.
func DeviceLogin(ctx context.Context, bin, home string, onCode func(Device)) error {
	type result struct {
		id  string
		ok  bool
		err string
	}
	done := make(chan result, 4)
	srv, err := launch(ctx, &harness.Spec{Binary: bin, HomeDir: home}, func(method string, params json.RawMessage) {
		if method != "account/login/completed" {
			return
		}
		var n struct {
			LoginID *string `json:"loginId"`
			Success bool    `json:"success"`
			Error   *string `json:"error"`
		}
		_ = json.Unmarshal(params, &n)
		r := result{ok: n.Success}
		if n.LoginID != nil {
			r.id = *n.LoginID
		}
		if n.Error != nil {
			r.err = *n.Error
		}
		done <- r
	}, nil)
	if err != nil {
		return fmt.Errorf("%w: %w", harness.ErrNoDevice, err)
	}
	defer srv.kill()
	var res struct {
		LoginID string `json:"loginId"`
		URL     string `json:"verificationUrl"`
		Code    string `json:"userCode"`
	}
	if err := srv.c.Call(ctx, "account/login/start", map[string]any{"type": "chatgptDeviceCode"}, &res); err != nil {
		return fmt.Errorf("%w: %w", harness.ErrNoDevice, srv.why(err))
	}
	onCode(Device{Code: res.Code, URL: res.URL, Expires: time.Now().Add(DeviceTTL)})
	wctx, cancel := context.WithTimeout(ctx, DeviceTTL)
	defer cancel()
	for {
		select {
		case r := <-done:
			if r.id != "" && r.id != res.LoginID {
				continue
			}
			if !r.ok {
				if r.err == "" {
					r.err = "the sign-in did not finish"
				}
				return errors.New(r.err)
			}
			return nil
		case <-srv.done:
			return srv.why(rpc.ErrClosed)
		case <-wctx.Done():
			if ctx.Err() != nil {
				return errors.New("the sign-in was stopped")
			}
			cctx, c2 := context.WithTimeout(context.Background(), 5*time.Second)
			_ = srv.c.Call(cctx, "account/login/cancel", map[string]any{"loginId": res.LoginID}, nil)
			c2()
			return errors.New("the sign-in code expired")
		}
	}
}
