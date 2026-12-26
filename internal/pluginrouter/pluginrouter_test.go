package pluginrouter

import (
	"encoding/json"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/", AuthMiddleware("test-token"), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for _, tc := range []struct {
		name, header string
		want         int
	}{
		{"valid", "Bearer test-token", http.StatusNoContent},
		{"missing", "", http.StatusForbidden},
		{"wrong token", "Bearer wrong", http.StatusForbidden},
		{"wrong scheme", "Basic test-token", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.header)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestGeneratorResponse(t *testing.T) {
	client := fake.NewSimpleClientset(
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "example", Namespace: "argocd"}, Data: map[string][]byte{"some.key": []byte("default")}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "example", Namespace: "other"}, Data: map[string][]byte{"some.key": []byte("explicit")}},
	)
	router := newRouter(client, "token")
	for _, tc := range []struct{ name, body, value string }{
		{"default namespace", `{"input":{"parameters":{"secretName":"example"}}}`, "default"},
		{"explicit namespace", `{"input":{"parameters":{"secretName":"example","namespaceName":"other"}}}`, "explicit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/getparams.execute", strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer token")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			var response struct {
				Output struct {
					Parameters []map[string]interface{} `json:"parameters"`
				} `json:"output"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if len(response.Output.Parameters) != 1 {
				t.Fatalf("parameters = %#v", response.Output.Parameters)
			}
			got := response.Output.Parameters[0]
			if got["secretName"] != "example" || got["some_key"] != tc.value {
				t.Errorf("parameters = %#v", got)
			}
		})
	}
}

func TestGeneratorRejectsInvalidJSON(t *testing.T) {
	router := newRouter(fake.NewSimpleClientset(), "token")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/getparams.execute", strings.NewReader("{"))
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}
