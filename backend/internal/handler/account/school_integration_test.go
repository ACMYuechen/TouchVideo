//go:build integration

package account_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	logic "github.com/ACMYuechen/TouchVideo/backend/internal/logic/account"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

func TestSchoolSelection(t *testing.T) {
	f := setup(t, nil)
	const path = "users/me/school"
	const aEmail, bEmail = "campus-a@example.org", "campus-b@example.org"
	f.request("GET", "schools", "", nil, 401, "UNAUTHENTICATED")
	f.request("PUT", path, "", body{"school_id": "demo-lake"}, 401, "UNAUTHENTICATED")
	a := f.login("code", aEmail, f.send(aEmail, "login", ""))
	b := f.login("code", bEmail, f.send(bEmail, "login", ""))
	if a.User.School != nil || a.User.SchoolUnavailable {
		t.Fatal("new account should have no school")
	}
	var schools []types.School
	if err := json.Unmarshal(f.request("GET", "schools", a.Token, nil, 200, "OK"), &schools); err != nil || len(schools) < 2 {
		t.Fatal("expected two test schools")
	}
	first, second := body{"school_id": schools[0].ID}, body{"school_id": schools[1].ID}
	f.request("PUT", path, a.Token, body{}, 400, "INVALID_ARGUMENT")
	f.request("PUT", path, a.Token, body{"school_id": "retired"}, 400, "SCHOOL_UNAVAILABLE")
	f.request("PUT", path, a.Token, body{"school_id": schools[0].ID, "user_id": b.User.ID}, 400, "INVALID_ARGUMENT")

	check := func(raw json.RawMessage, id string, want types.School) {
		t.Helper()
		var user types.CurrentUser
		if json.Unmarshal(raw, &user) != nil || user.ID != id || user.School == nil || *user.School != want || user.SchoolUnavailable {
			t.Fatal("school did not match current account")
		}
	}
	for range 2 {
		check(f.request("PUT", path, a.Token, first, 200, "OK"), a.User.ID, schools[0])
	}
	f.request("PUT", path, a.Token, second, 409, "SCHOOL_LOCKED")
	check(f.request("PUT", path, b.Token, second, 200, "OK"), b.User.ID, schools[1])
	check(f.request("GET", "users/me", a.Token, nil, 200, "OK"), a.User.ID, schools[0])
	check(f.request("GET", "users/me", b.Token, nil, 200, "OK"), b.User.ID, schools[1])

	time.Sleep(1100 * time.Millisecond)
	const password = "school selection test password"
	code := f.send(aEmail, "set_password", a.Token)
	f.request("PUT", "users/me/password", a.Token, body{"code": code, "new_password": password}, 200, "OK")
	f.request("PUT", path, a.Token, first, 401, "UNAUTHENTICATED")
	again := f.login("password", aEmail, password)
	other := f.login("code", bEmail, f.send(bEmail, "login", ""))
	if again.User.School == nil || *again.User.School != schools[0] || other.User.School == nil || *other.User.School != schools[1] {
		t.Fatal("school must survive both login methods")
	}

	// Recreate the logic as if the API restarted with the first school disabled.
	c := f.Config
	c.Schools = []config.SchoolConfig{{ID: schools[0].ID, Name: schools[0].Name}, {ID: schools[1].ID, Name: schools[1].Name, Enabled: true}}
	common, err := logic.NewCommonLogic(accountmodel.NewUsersModel(f.DB), f.Redis, f.mail, c)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), "PUT", "/api/v1/"+path, nil)
	req.Header.Set("Authorization", "Bearer "+again.Token)
	f.Session(func(w http.ResponseWriter, r *http.Request) {
		me, err := logic.NewMeLogic(r.Context(), common).Me()
		if err != nil || me.Data.School != nil || !me.Data.SchoolUnavailable {
			t.Fatal("disabled school should be marked unavailable")
		}
		list, err := logic.NewListSchoolsLogic(r.Context(), common).ListSchools()
		if err != nil || len(list.Data) != 1 || list.Data[0] != schools[1] {
			t.Fatal("disabled school was listed")
		}
		selectSchool := logic.NewSelectSchoolLogic(r.Context(), common)
		if _, err := selectSchool.SelectSchool(&types.SelectSchoolRequest{SchoolID: schools[0].ID}); err != accountmodel.ErrSchoolUnavailable {
			t.Fatal("disabled school was accepted")
		}
		if _, err := selectSchool.SelectSchool(&types.SelectSchoolRequest{SchoolID: schools[1].ID}); err != nil {
			t.Fatal(err)
		}
	})(httptest.NewRecorder(), req)
	check(f.request("GET", "users/me", again.Token, nil, 200, "OK"), a.User.ID, schools[1])
}

func TestConcurrentSchoolSelection(t *testing.T) {
	f := setup(t, nil)
	const email = "school-race@example.org"
	login := f.login("code", email, f.send(email, "login", ""))
	req := httptest.NewRequestWithContext(t.Context(), "PUT", "/api/v1/users/me/school", nil)
	req.Header.Set("Authorization", "Bearer "+login.Token)
	// Both writes see the same pre-selection snapshot in the authenticated context.
	f.Session(func(w http.ResponseWriter, r *http.Request) {
		results := make(chan error, 4)
		for _, id := range []string{"demo-lake", "demo-bay", "demo-lake", "demo-bay"} {
			go func() {
				_, err := logic.NewSelectSchoolLogic(r.Context(), f.Account).SelectSchool(&types.SelectSchoolRequest{SchoolID: id})
				results <- err
			}()
		}
		var wins, conflicts int
		for range cap(results) {
			switch err := <-results; err {
			case nil:
				wins++
			case accountmodel.ErrSchoolLocked:
				conflicts++
			default:
				t.Error(err)
			}
		}
		if wins != 2 || conflicts != 2 {
			t.Fatalf("expected two idempotent successes and two conflicts, got %d and %d", wins, conflicts)
		}
	})(httptest.NewRecorder(), req)
	var current types.CurrentUser
	if json.Unmarshal(f.request("GET", "users/me", login.Token, nil, 200, "OK"), &current) != nil || current.School == nil {
		t.Fatal("school not persisted")
	}
}
