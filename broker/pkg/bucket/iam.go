package bucket

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/app/shared/common/bucketpath"
)

// IAM is the AWS IAM Query API of the S3 server: AWS's own (https://iam.amazonaws.com) or the one SeaweedFS serves
// on its S3 port. It makes one user a worker, with a policy that opens the workspace's assets and nothing else.
type IAM struct {
	Endpoint             string
	AccessKey, SecretKey string
	HTTP                 *http.Client
	// now is the signing clock; tests set it.
	now func() time.Time
}

// IAMError is an answer the IAM API refused, with its code (EntityAlreadyExists, NoSuchEntity, AccessDenied).
type IAMError struct {
	Status        int
	Code, Message string
}

func (e *IAMError) Error() string {
	return fmt.Sprintf("IAM %s (%d): %s", e.Code, e.Status, e.Message)
}

// Key is an access key pair.
type Key struct {
	AccessKey, SecretKey string
}

func (c *IAM) call(ctx context.Context, form url.Values, out any) error {
	form.Set("Version", "2010-05-08")
	body := form.Encode()
	u, err := url.Parse(strings.TrimRight(c.Endpoint, "/") + "/")
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	now := time.Now
	if c.now != nil {
		now = c.now
	}
	sign(req, u.Host, body, c.AccessKey, c.SecretKey, now().UTC())
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		var e struct {
			Error struct {
				Code    string `xml:"Code"`
				Message string `xml:"Message"`
			} `xml:"Error"`
		}
		_ = xml.Unmarshal(b, &e)
		return &IAMError{Status: res.StatusCode, Code: e.Error.Code, Message: e.Error.Message}
	}
	if out == nil {
		return nil
	}
	return xml.Unmarshal(b, out)
}

// sign signs an IAM request with AWS Signature Version 4: the service is iam and the region us-east-1, as AWS's
// global IAM endpoint wants.
func sign(req *http.Request, host, body, access, secret string, now time.Time) {
	const region, service = "us-east-1", "iam"
	amz := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	req.Header.Set("X-Amz-Date", amz)
	signed := "content-type;host;x-amz-date"
	canon := strings.Join([]string{
		http.MethodPost, "/", "",
		"content-type:" + req.Header.Get("Content-Type"), "host:" + host, "x-amz-date:" + amz, "",
		signed, hexSHA(body),
	}, "\n")
	scope := day + "/" + region + "/" + service + "/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amz + "\n" + scope + "\n" + hexSHA(canon)
	k := mac(mac(mac(mac([]byte("AWS4"+secret), day), region), service), "aws4_request")
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+access+"/"+scope+", SignedHeaders="+signed+", Signature="+hex.EncodeToString(mac(k, toSign)))
}

func mac(key []byte, s string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(s))
	return h.Sum(nil)
}

func hexSHA(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// Put sets the user's policy, the one Mint put there before; a user that is not there is not an error.
func (c *IAM) Put(ctx context.Context, user, policy string) error {
	err := c.call(ctx, url.Values{"Action": {"PutUserPolicy"}, "UserName": {user}, "PolicyName": {"assets"}, "PolicyDocument": {policy}}, nil)
	if gone(err) {
		return nil
	}
	return err
}

// Mint makes the user name (or takes the one there), puts its policy and makes a new access key for it.
func (c *IAM) Mint(ctx context.Context, user, policy string) (Key, error) {
	err := c.call(ctx, url.Values{"Action": {"CreateUser"}, "UserName": {user}}, nil)
	var e *IAMError
	if err != nil && (!errors.As(err, &e) || e.Code != "EntityAlreadyExists") {
		return Key{}, err
	}
	if err := c.call(ctx, url.Values{"Action": {"PutUserPolicy"}, "UserName": {user}, "PolicyName": {"assets"}, "PolicyDocument": {policy}}, nil); err != nil {
		return Key{}, err
	}
	var out struct {
		Key struct {
			AccessKeyID     string `xml:"AccessKeyId"`
			SecretAccessKey string `xml:"SecretAccessKey"`
		} `xml:"CreateAccessKeyResult>AccessKey"`
	}
	if err := c.call(ctx, url.Values{"Action": {"CreateAccessKey"}, "UserName": {user}}, &out); err != nil {
		return Key{}, err
	}
	if out.Key.AccessKeyID == "" || out.Key.SecretAccessKey == "" {
		return Key{}, &IAMError{Status: http.StatusBadGateway, Code: "NoKey", Message: "CreateAccessKey answered no key"}
	}
	return Key{AccessKey: out.Key.AccessKeyID, SecretKey: out.Key.SecretAccessKey}, nil
}

// Revoke deletes the user's access keys, its policy and the user. A user already gone is not an error.
func (c *IAM) Revoke(ctx context.Context, user string) error {
	var keys struct {
		IDs []string `xml:"ListAccessKeysResult>AccessKeyMetadata>member>AccessKeyId"`
	}
	if err := c.call(ctx, url.Values{"Action": {"ListAccessKeys"}, "UserName": {user}}, &keys); err != nil {
		if gone(err) {
			return nil
		}
		return err
	}
	for _, id := range keys.IDs {
		if err := c.call(ctx, url.Values{"Action": {"DeleteAccessKey"}, "UserName": {user}, "AccessKeyId": {id}}, nil); err != nil && !gone(err) {
			return err
		}
	}
	if err := c.call(ctx, url.Values{"Action": {"DeleteUserPolicy"}, "UserName": {user}, "PolicyName": {"assets"}}, nil); err != nil && !gone(err) {
		return err
	}
	if err := c.call(ctx, url.Values{"Action": {"DeleteUser"}, "UserName": {user}}, nil); err != nil && !gone(err) {
		return err
	}
	return nil
}

func gone(err error) bool {
	var e *IAMError
	return errors.As(err, &e) && e.Code == "NoSuchEntity"
}

// Policy lets machine read the workspace's assets and write only its own staging folder, and list both: the broker
// copies a staged file into the assets once its project takes it. No bucket-wide action (GetBucketLocation):
// SeaweedFS turns one into reading every object of the bucket.
func Policy(bucket, workspace, machine string) string {
	return fmt.Sprintf(`{"Version":"2012-10-17","Statement":[`+
		`{"Effect":"Allow","Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%[1]s/%[2]s*"]},`+
		`{"Effect":"Allow","Action":["s3:GetObject","s3:PutObject","s3:DeleteObject","s3:AbortMultipartUpload","s3:ListMultipartUploadParts"],"Resource":["arn:aws:s3:::%[1]s/%[3]s*"]},`+
		`{"Effect":"Allow","Action":["s3:ListBucket"],"Resource":["arn:aws:s3:::%[1]s"],"Condition":{"StringLike":{"s3:prefix":["%[2]s*","%[3]s*"]}}}]}`,
		bucket, bucketpath.Assets(workspace), bucketpath.Machine(workspace, machine))
}
