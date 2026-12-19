package letit_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	letit "github.com/Businnect/letit_go"
	"github.com/Businnect/letit_go/resources"
	"github.com/Businnect/letit_go/schemas"
)

const row = `{"title":"T","slug":"t","body":"B","category":"GUIDE","summary":"","cover":null,"is_featured":false,"is_unlisted":false,"language":"en","updated_at":null,"author":null,"published_at":"2026-12-01T00:00:00"}`

var ctx = context.Background()

type seen struct{ line, token, body string }

// mock answers every call with a fixed status and body and records the last request.
func mock(t *testing.T, status int, body string) (*letit.Client, *seen) {
	t.Helper()
	s := &seen{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		*s = seen{r.Method + " " + r.URL.RequestURI(), r.Header.Get("USER-API-TOKEN"), string(data)}
		w.WriteHeader(status)
		if status != http.StatusNoContent {
			_, _ = io.WriteString(w, body)
		}
	}))
	t.Cleanup(server.Close)
	return letit.NewClient("test-token", server.URL+"/"), s
}

func check(t *testing.T, err error, s *seen, line string, parts ...string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if s.line != line || s.token != "test-token" {
		t.Fatalf("got %q with token %q, want %q", s.line, s.token, line)
	}
	for _, part := range parts {
		if !strings.Contains(s.body, part) {
			t.Fatalf("body %q lacks %q", s.body, part)
		}
	}
}

func field(name, value string) string { return `name="` + name + "\"\r\n\r\n" + value + "\r\n" }

func logo() *resources.FilePayload {
	return &resources.FilePayload{Filename: "a.png", Reader: strings.NewReader("abc"), MimeType: "image/png"}
}

func TestMicropostCreate(t *testing.T) {
	c, s := mock(t, 201, `{"public_id":"p1","link":"/post/p1"}`)
	title, parent := "Hello", "p0"
	post, err := c.Micropost.Create(ctx, resources.CreateMicropostRequest{
		Title: &title, Body: "First post", AllowComments: true, ParentMicropostPublicID: &parent, File: logo(),
	})
	check(t, err, s, "POST /api/v1/client/micropost", field("title", "Hello"), field("post_type", "TEXT"), field("allow_comments", "true"),
		field("is_draft", "false"), field("parent_micropost_public_id", "p0"), `name="file"; filename="a.png"`, "\r\n\r\nabc\r\n")
	if post.PublicID != "p1" {
		t.Fatalf("got %v", post)
	}
}

func TestMicropostDeleteAndVoteNameThePostInTheBody(t *testing.T) {
	c, s := mock(t, 204, "")
	check(t, c.Micropost.Delete(ctx, "p1"), s, "DELETE /api/v1/client/micropost", `{"public_id":"p1"}`)
	c, s = mock(t, 200, `{"user_voted":true}`)
	vote, err := c.Micropost.Vote(ctx, "p1")
	check(t, err, s, "PATCH /api/v1/client/micropost/vote", `{"public_id":"p1"}`)
	if !vote.UserVoted {
		t.Fatal("the vote was not read")
	}
}

func TestJobCreateAndDelete(t *testing.T) {
	c, s := mock(t, 201, `{"slug":"dev-acme"}`)
	job, err := c.Job.CreateWithCompany(ctx, resources.CreateUserJobRequest{
		CompanyName: "Acme", CompanyDescription: "Tools", CompanyWebsite: "https://acme.example", JobTitle: "Dev",
		JobDescription: "Code", JobHowToApply: "By mail", CompanyLogo: logo(), JobType: schemas.JobTypePartTime,
	})
	check(t, err, s, "POST /api/v1/client/job", field("company_name", "Acme"), field("job_location", "REMOTE"), field("job_type", "PARTTIME"),
		field("job_category", "PROGRAMMING"), field("job_experience_level", "ALL"), `name="company_logo"; filename="a.png"`)
	if job.Slug != "dev-acme" {
		t.Fatalf("got %v", job)
	}
	c, s = mock(t, 204, "")
	check(t, c.Job.Delete(ctx, "dev-acme"), s, "DELETE /api/v1/client/job", `{"slug":"dev-acme"}`)
}

func TestBlogListAndGet(t *testing.T) {
	c, s := mock(t, 200, `{"list":[`+row+`],"total_list":1,"total_pages":1}`)
	category, limit := string(schemas.AdminBlogCategoryGuide), 5
	page, err := c.AdminBlog.ListWithParams(ctx, resources.ListAdminBlogsRequest{Category: &category, Limit: &limit})
	check(t, err, s, "GET /api/v1/client/admin/blog/list?category=GUIDE&limit=5")
	if page.TotalList != 1 || page.List[0].Category != schemas.AdminBlogCategoryGuide {
		t.Fatalf("got %v", page)
	}
	c, s = mock(t, 200, row)
	article, err := c.AdminBlog.Get(ctx, "t")
	check(t, err, s, "GET /api/v1/client/admin/blog?slug=t")
	if article["title"] != "T" {
		t.Fatalf("got %v", article)
	}
	c, _ = mock(t, 200, "null")
	if article, err = c.AdminBlog.Get(ctx, "none"); err != nil || article != nil {
		t.Fatalf("got %v and %v", article, err)
	}
}

func TestErrorCarriesTheMessageOfTheAPI(t *testing.T) {
	for body, want := range map[string]string{
		`{"detail":"USER-API-TOKEN is not valid"}`: "api error: USER-API-TOKEN is not valid",
		`no json`: "api error: status 401",
	} {
		c, _ := mock(t, 401, body)
		if err := c.Job.Delete(ctx, "x"); err == nil || err.Error() != want {
			t.Errorf("got %v, want %s", err, want)
		}
	}
}

func TestLiveSmokeReadOnly(t *testing.T) {
	token := os.Getenv("LETIT_TEST_TOKEN")
	if token == "" {
		t.Skip("LETIT_TEST_TOKEN not set")
	}
	if _, err := letit.NewClient(token, "https://api.letit.com").AdminBlog.List(ctx); err != nil {
		t.Fatal(err)
	}
}
