package feature_test

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func pngFile(t *testing.T) webtest.File {
	t.Helper()

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: "avatar", Name: "me.png", Content: buf.Bytes()}
}

func TestUsersCanUploadReplaceAndRemoveTheirAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).Upload("/settings/avatar", nil, pngFile(t)).AssertRedirect("/settings/profile")
	user = reload(t, client, user)
	if user.AvatarPath == nil {
		t.Fatal("no avatar path was saved")
	}
	first := *user.AvatarPath
	client.Disk("public").AssertExists(first)
	client.Get("/storage/" + first).AssertOK()

	client.ActingAs(&user).Upload("/settings/avatar", nil, pngFile(t)).AssertRedirect("/settings/profile")
	user = reload(t, client, user)
	client.Disk("public").AssertMissing(first).AssertExists(*user.AvatarPath)

	client.ActingAs(&user).Delete("/settings/avatar").AssertRedirect("/settings/profile")
	client.Disk("public").AssertMissing(*user.AvatarPath)
	if reload(t, client, user).AvatarPath != nil {
		t.Error("the avatar path was not cleared")
	}
}

func TestAvatarsMustBeRealImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	disguised := webtest.File{Field: "avatar", Name: "me.png", Content: []byte("#!/bin/sh\necho not an image")}
	svg := webtest.File{Field: "avatar", Name: "me.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}

	client.ActingAs(&user).Upload("/settings/avatar", nil, disguised).AssertInvalid("avatar")
	client.ActingAs(&user).Upload("/settings/avatar", nil, svg).AssertInvalid("avatar")
	client.ActingAs(&user).Upload("/settings/avatar", nil).AssertInvalid("avatar")
}

func TestDeletingAUserDeletesTheirAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&user).Upload("/settings/avatar", nil, pngFile(t))
	path := *reload(t, client, user).AvatarPath

	client.ActingAs(&admin).DeleteJSON(userPath(user, "")).AssertRedirect("/users")

	client.Disk("public").AssertMissing(path)
}
