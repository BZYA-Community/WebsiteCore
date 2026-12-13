package security

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

const aliyunSMSRequestTimeout = 10 * time.Second

type aliyunSmsServant struct {
	accessKeyID     string
	accessKeySecret string
	signName        string
	templateCode    string
	client          *http.Client
}

func newAliyunSmsServant() *aliyunSmsServant {
	s := &aliyunSmsServant{client: &http.Client{
		Timeout:       aliyunSMSRequestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	if c := conf.SmsAliyunSetting; c != nil {
		s.accessKeyID = strings.TrimSpace(c.AccessKeyID)
		s.accessKeySecret = strings.TrimSpace(c.AccessKeySecret)
		s.signName = strings.TrimSpace(c.SignName)
		s.templateCode = strings.TrimSpace(c.TemplateCode)
	}
	return s
}

// SendPhoneCaptcha uses the approved ${code} template; expiry is enforced locally.
func (s *aliyunSmsServant) SendPhoneCaptcha(phone, captcha string, _ time.Duration) error {
	if s.accessKeyID == "" || s.accessKeySecret == "" || s.signName == "" || s.templateCode == "" {
		return fmt.Errorf("aliyun SMS provider is not configured")
	}
	params, err := json.Marshal(map[string]string{"code": captcha})
	if err != nil {
		return err
	}
	query := url.Values{
		"PhoneNumbers": {phone}, "SignName": {s.signName},
		"TemplateCode": {s.templateCode}, "TemplateParam": {string(params)},
	}.Encode()
	req, err := http.NewRequest(http.MethodPost, "https://dysmsapi.aliyuncs.com/?"+strings.ReplaceAll(query, "+", "%20"), nil)
	if err != nil {
		return fmt.Errorf("aliyun SMS request could not be created")
	}
	req.Header.Set("x-acs-action", "SendSms")
	req.Header.Set("x-acs-version", "2017-05-25")
	req.Header.Set("x-acs-date", time.Now().UTC().Format(time.RFC3339))
	req.Header.Set("x-acs-signature-nonce", rand.Text())
	signAliyunRequest(req, s.accessKeyID, s.accessKeySecret)
	// SendSms has no idempotency guarantee: an ambiguous failure must not be retried.
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("aliyun SMS provider request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("aliyun SMS provider returned HTTP %d", resp.StatusCode)
	}
	var result struct{ Code string }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil || result.Code == "" {
		return fmt.Errorf("invalid aliyun SMS provider response")
	}
	if result.Code != "OK" {
		return fmt.Errorf("aliyun SMS provider rejected request (%s)", result.Code)
	}
	return nil
}

// Use the SDK's ACS3 canonicalization and signature with the fixed SMS request.
func signAliyunRequest(req *http.Request, accessKeyID, accessKeySecret string) {
	algorithm := dara.String("ACS3-HMAC-SHA256")
	payloadHash := hex.EncodeToString(openapiutil.Hash(nil, algorithm))
	req.Header.Set("x-acs-content-sha256", payloadHash)
	headers := map[string]*string{"host": dara.String(req.URL.Host)}
	for _, name := range []string{"x-acs-action", "x-acs-content-sha256", "x-acs-date", "x-acs-signature-nonce", "x-acs-version"} {
		headers[name] = dara.String(req.Header.Get(name))
	}
	query := make(map[string]*string)
	for key, values := range req.URL.Query() {
		query[key] = dara.String(values[0])
	}
	request := &dara.Request{Method: dara.String(req.Method), Pathname: dara.String(req.URL.EscapedPath()), Headers: headers, Query: query}
	value := openapiutil.GetAuthorization(request, algorithm, dara.String(payloadHash), dara.String(accessKeyID), dara.String(accessKeySecret))
	req.Header.Set("Authorization", dara.StringValue(value))
}
