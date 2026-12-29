package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	if err := hashid.Init(hashid.Config{
		Salt:      "handler-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

type idRequest struct {
	ID   id.User          `json:"id" form:"id" uri:"id"`
	Note *id.Conversation `json:"note" form:"note" uri:"note"`
}

func TestGinIDBinding(t *testing.T) {
	hash, err := id.User(7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	id := string(hash)
	h := &Handler{}

	ok := idRequest{}
	if err := h.BindJSON(jsonContext(t, `{"id":"`+id+`"}`), &ok); err != nil {
		t.Fatal(err)
	}
	if ok.ID != 7 || ok.Note != nil {
		t.Fatalf("json = %+v", ok)
	}

	assertInvalidInput(t, h.BindJSON(jsonContext(t, `{"id":"not-an-id"}`), &idRequest{}))
	assertInvalidInput(t, h.BindJSON(jsonContext(t, `{"id":1}`), &idRequest{}))
	assertInvalidInput(t, h.BindJSON(jsonContext(t, `{}`), &idRequest{}))

	query := idRequest{}
	if err := h.BindQuery(queryContext(t, "/?id="+id), &query); err != nil {
		t.Fatal(err)
	}
	if query.ID != 7 {
		t.Fatalf("query id = %d", query.ID)
	}
	assertInvalidInput(t, h.BindQuery(queryContext(t, "/?id=bad"), &idRequest{}))
	assertInvalidInput(t, h.BindQuery(queryContext(t, "/"), &idRequest{}))

	path := idRequest{}
	if err := h.BindURI(uriContext(t, id), &path); err != nil {
		t.Fatal(err)
	}
	if path.ID != 7 {
		t.Fatalf("path id = %d", path.ID)
	}
	assertInvalidInput(t, h.BindURI(uriContext(t, "bad"), &idRequest{}))
}

func assertInvalidInput(t *testing.T, err error) {
	t.Helper()
	class := classify.Classify(err)
	if class.Key != errs.ValidationInvalidInputKey || class.HTTPStatus != http.StatusBadRequest {
		t.Fatalf("class = %+v, err = %v", class, err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	transport.AbortWithError(c, logger.Nop(), err)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body = %s", w.Code, w.Body.String())
	}
}

func jsonContext(t *testing.T, body string) *gin.Context {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c
}

func queryContext(t *testing.T, rawURL string) *gin.Context {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, rawURL, nil)
	return c
}

func uriContext(t *testing.T, id string) *gin.Context {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/users/"+id, nil)
	c.Params = gin.Params{{Key: "id", Value: id}}
	return c
}
