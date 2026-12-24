package auth

import (
	"ai-closet-server/internal/infrastructure/database"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestLegacyRegistration(t *testing.T) {
	dsn := os.Getenv("TEST_LEGACY_DSN")
	if dsn == "" {
		t.Skip("requires legacy PostgreSQL schema")
	}
	db, e := database.OpenPostgres(dsn)
	if e != nil {
		t.Fatal(e)
	}
	pool, _ := db.DB()
	defer pool.Close()
	tx := db.Begin()
	defer tx.Rollback()
	for _, q := range []string{
		"CREATE TEMP TABLE users (LIKE users INCLUDING ALL) ON COMMIT DROP",
		"ALTER TABLE pg_temp.users ALTER COLUMN id DROP DEFAULT, ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY",
		"CREATE TEMP TABLE sessions (LIKE sessions INCLUDING ALL) ON COMMIT DROP",
	} {
		if e := tx.Exec(q).Error; e != nil {
			t.Fatal(e)
		}
	}
	mail := &fakeMail{}
	v := NewVerifier(mail)
	if e := v.Send("test@example.com", "test"); e != nil {
		t.Fatal(e)
	}
	code := regexp.MustCompile("[0-9]{6}").FindString(mail.body)
	r := gin.New()
	RegisterRoutes(r, tx, v)
	for _, path := range []string{"register", "login"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/auth/"+path, strings.NewReader(`{"email":"test@example.com","password":"strongpass","code":"`+code+`"}`)))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	var n int64
	if e := tx.Raw("SELECT count(*) FROM sessions s JOIN users u ON s.user_id=u.id::text").Scan(&n).Error; e != nil || n != 2 {
		t.Fatal(n, e)
	}
}
