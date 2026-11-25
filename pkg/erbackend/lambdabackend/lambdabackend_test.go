package lambdabackend

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
)

func TestRequestBodyLimit(t *testing.T) {
	largeResponse := strings.Repeat("r", maxRequestBodyBytes+1)
	for _, format := range []struct {
		name string
		v2   bool
	}{{"1.0", false}, {"2.0", true}} {
		t.Run(format.name, func(t *testing.T) {
			invocations := 0
			backend := &lambdaBackend{
				functionName: "test",
				isPayloadV2:  format.v2,
				lambda: lambda.New(lambda.Options{
					Region:      "us-east-1",
					Credentials: aws.AnonymousCredentials{},
					HTTPClient: lambdaTestClient(func(r *http.Request) (*http.Response, error) {
						invocations++
						_ = r.Body.Close()
						return &http.Response{
							StatusCode: http.StatusOK,
							Body: io.NopCloser(io.MultiReader(
								strings.NewReader(`{"statusCode":200,"body":"`),
								strings.NewReader(largeResponse),
								strings.NewReader(`"}`),
							)),
						}, nil
					}),
				}),
			}

			for _, tc := range []struct {
				name string
				body io.Reader
				code int
			}{
				{"at limit", strings.NewReader(strings.Repeat("b", maxRequestBodyBytes)), http.StatusOK},
				{"over limit", strings.NewReader(strings.Repeat("b", maxRequestBodyBytes+1)), http.StatusRequestEntityTooLarge},
				{"over limit without Content-Length", io.NopCloser(strings.NewReader(strings.Repeat("b", maxRequestBodyBytes+1))), http.StatusRequestEntityTooLarge},
			} {
				t.Run(tc.name, func(t *testing.T) {
					invocations = 0
					response := httptest.NewRecorder()
					backend.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", tc.body))
					if response.Code != tc.code {
						t.Fatalf("status = %d, want %d", response.Code, tc.code)
					}
					if tc.code == http.StatusOK {
						if invocations != 1 || response.Body.String() != largeResponse {
							t.Fatalf("expected one invocation and its full response, got %d invocations and %d response bytes", invocations, response.Body.Len())
						}
					} else if invocations != 0 {
						t.Fatalf("invoked Lambda %d times for a rejected request", invocations)
					}
				})
			}
		})
	}
}

type lambdaTestClient func(*http.Request) (*http.Response, error)

func (fn lambdaTestClient) Do(r *http.Request) (*http.Response, error) {
	return fn(r)
}
