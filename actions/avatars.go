package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// AvatarDisk is the public disk avatars live on, served at /storage.
const AvatarDisk = "public"

// ReplaceAvatar stores the upload under a random name (so browsers never show a cached old photo), then
// deletes the previous file.
func ReplaceAvatar(r *web.Request, user *models.User, upload *web.Upload) error {
	previous := user.AvatarPath

	path, err := upload.Store(r, storage.Use(AvatarDisk), "avatars")
	if err != nil {
		return err
	}
	if err := model.Update(r, user, db.Values{"avatar_path": path}); err != nil {
		return err
	}

	return deleteAvatarFile(r, previous)
}

func RemoveAvatar(ctx context.Context, user *models.User) error {
	previous := user.AvatarPath
	if err := model.Update(ctx, user, db.Values{"avatar_path": nil}); err != nil {
		return err
	}

	return deleteAvatarFile(ctx, previous)
}

// DeleteAvatarFile cleans up after a deleted user.
func DeleteAvatarFile(ctx context.Context, user *models.User) error {
	return deleteAvatarFile(ctx, user.AvatarPath)
}

func deleteAvatarFile(ctx context.Context, path *string) error {
	if path == nil {
		return nil
	}

	return storage.Use(AvatarDisk).Delete(ctx, *path)
}
