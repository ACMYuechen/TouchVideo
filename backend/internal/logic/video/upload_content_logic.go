// Code scaffolded by goctl. No recover, Safe to edit.

package video

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadContentLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewUploadContentLogic(ctx context.Context, common *CommonLogic) *UploadContentLogic {
	return &UploadContentLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *UploadContentLogic) UploadContent(req *types.UploadRequest, body io.Reader, token string) (*types.UploadResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	u, err := l.owned(l.ctx, user.ID, req.ID)
	if err != nil {
		return nil, err
	}
	if u.Status != model.Pending && u.Status != model.Failed {
		return l.result(l.ctx, u)
	}
	if !l.account.HasSchool(user, u.SchoolID) {
		return nil, accountmodel.ErrSchoolUnavailable
	}
	select {
	case l.receiving <- struct{}{}:
		defer func() { <-l.receiving }()
	default:
		return nil, errBusy
	}
	won, err := l.uploads.Claim(l.ctx, u, rand.Text())
	if errors.Is(err, model.ErrBusy) {
		return nil, errBusy
	}
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if !won {
		return NewGetUploadLogic(l.ctx, l.CommonLogic).GetUpload(req)
	}

	start := time.Now()
	name := fmt.Sprintf("%d-%s", u.ID, u.Attempt)
	tmp := filepath.Join(l.dir, name+".part")
	defer os.Remove(tmp)
	key := name + ".mp4"
	n, err := l.save(u, user, body, token, tmp, key)
	if err == nil {
		l.Infof("upload=%d bytes=%d elapsed=%s completed", u.ID, n, time.Since(start))
		return l.result(l.ctx, u)
	}

	// The client may disconnect after sending the last byte, during probing or SQL.
	// Fail below is conditional on owning the active attempt, even on commit ambiguity.
	if errors.Is(l.ctx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
		err = errInterrupted
	}
	code, retry := failure(err)
	l.Infof("upload=%d bytes=%d elapsed=%s code=%s", u.ID, n, time.Since(start), code)
	// Even a disconnect must release the slot. If commit outcome is unknown,
	// remove the file only after invalidating this exact attempt in MySQL.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(l.ctx), 5*time.Second)
	defer cancel()
	if l.uploads.Fail(ctx, u, code, retry) == nil {
		_ = os.Remove(filepath.Join(l.dir, key))
	}
	return nil, err
}

func failure(err error) (string, bool) {
	var e *response.Error
	switch {
	case errors.As(err, &e):
		return e.Code, err != errMedia && err != errLarge
	case errors.Is(err, accountmodel.ErrSchoolUnavailable):
		return "SCHOOL_UNAVAILABLE", false
	case errors.Is(err, accountmodel.ErrSession):
		return "UNAUTHENTICATED", true
	default:
		return "DEPENDENCY_UNAVAILABLE", true
	}
}

func (l *UploadContentLogic) save(u *model.Uploads, user accountmodel.Users, body io.Reader, token, tmp, key string) (int64, error) {
	var stat syscall.Statfs_t
	if syscall.Statfs(l.dir, &stat) != nil || stat.Bavail*uint64(stat.Bsize) < uint64(u.SizeBytes)+(32<<20) {
		return 0, errStorage
	}
	n, err := writeFile(tmp, body, u)
	if err != nil {
		return n, err
	}
	if l.uploads.Verify(l.ctx, u) != nil {
		return n, accountmodel.ErrDependency
	}
	duration, err := l.inspect(l.ctx, tmp)
	if err != nil {
		return n, err
	}
	current, err := l.account.Authenticate(l.ctx, token)
	if err != nil {
		return n, err
	}
	if current.ID != user.ID || current.AuthVersion != user.AuthVersion {
		return n, accountmodel.ErrSession
	}
	if !l.account.HasSchool(current, u.SchoolID) {
		return n, accountmodel.ErrSchoolUnavailable
	}
	if os.Rename(tmp, filepath.Join(l.dir, key)) != nil {
		return n, errStorage
	}
	err = l.uploads.Complete(l.ctx, u, user, key, duration)
	if err != nil && err != accountmodel.ErrSession && err != accountmodel.ErrSchoolUnavailable {
		return n, accountmodel.ErrDependency
	}
	return n, err
}

func writeFile(path string, body io.Reader, u *model.Uploads) (int64, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return 0, errStorage
	}
	hash := sha256.New()
	// Stop on the first excess byte even for chunked bodies without Content-Length.
	n, err := io.Copy(io.MultiWriter(f, hash), io.LimitReader(body, u.SizeBytes+1))
	if err == nil && n == u.SizeBytes {
		err = f.Sync()
	}
	closeErr := f.Close()
	var tooLarge *http.MaxBytesError
	var disk *os.PathError
	switch {
	case errors.As(err, &tooLarge):
		return n, errLarge
	case errors.As(err, &disk) || closeErr != nil || errors.Is(err, io.ErrShortWrite):
		return n, errStorage
	case err != nil || n < u.SizeBytes:
		return n, errInterrupted
	case n != u.SizeBytes || hex.EncodeToString(hash.Sum(nil)) != u.SHA256:
		return n, errMismatch
	}
	return n, nil
}
