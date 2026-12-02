package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/pkg/autoeq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeHeadphoneEQ struct {
	list       []autoeq.Headphone
	indexErr   error
	profileErr error
	downloads  int
}

func (f *fakeHeadphoneEQ) Index(context.Context) ([]autoeq.Headphone, error) {
	f.downloads++
	return f.list, f.indexErr
}

func (f *fakeHeadphoneEQ) Profile(_ context.Context, path string) (*autoeq.Profile, error) {
	if f.profileErr != nil {
		return nil, f.profileErr
	}
	return &autoeq.Profile{Name: path, Preamp: -6, Filters: []autoeq.Filter{{Type: "peaking", Freq: 1000, Gain: 3, Q: 1}}}, nil
}

func headphoneNames(list []autoeq.Headphone) []string {
	names := make([]string, len(list))
	for i, h := range list {
		names[i] = h.Name
	}
	return names
}

func TestMusicService_SearchHeadphones(t *testing.T) {
	src := &fakeHeadphoneEQ{list: []autoeq.Headphone{
		{Name: "Sennheiser HD 600", Source: "oratory1990", Path: "oratory1990/over-ear/Sennheiser HD 600"},
		{Name: "Sennheiser HD 650", Source: "oratory1990", Path: "oratory1990/over-ear/Sennheiser HD 650"},
		{Name: "Sennheiser HD 650", Source: "crinacle", Rig: "GRAS 43AG-7", Path: "crinacle/GRAS 43AG-7 over-ear/Sennheiser HD 650"},
		{Name: "Sony WH-1000XM4", Source: "Rtings", Path: "Rtings/over-ear/Sony WH-1000XM4"},
	}}
	svc := &MusicService{}
	svc.SetHeadphoneEQ(src)

	tests := []struct {
		query string
		want  []string
	}{
		{"hd650", []string{"Sennheiser HD 650", "Sennheiser HD 650"}},
		{"SENNHEISER  hd 6", []string{"Sennheiser HD 600", "Sennheiser HD 650", "Sennheiser HD 650"}},
		{"wh1000xm4", []string{"Sony WH-1000XM4"}},
		{"airpods", []string{}},
		{" - ", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got, err := svc.SearchHeadphones(context.Background(), tt.query)
			require.NoError(t, err)
			assert.Equal(t, tt.want, headphoneNames(got))
		})
	}
	assert.Equal(t, 1, src.downloads, "the list is downloaded once")
}

func TestMusicService_SearchHeadphonesLimit(t *testing.T) {
	src := &fakeHeadphoneEQ{}
	for i := range 60 {
		src.list = append(src.list, autoeq.Headphone{Name: fmt.Sprintf("Model %d", i), Path: fmt.Sprint(i)})
	}
	svc := &MusicService{}
	svc.SetHeadphoneEQ(src)

	got, err := svc.SearchHeadphones(context.Background(), "model")
	require.NoError(t, err)
	assert.Len(t, got, 50)
}

func TestMusicService_HeadphoneListFailure(t *testing.T) {
	ctx := context.Background()
	unconfigured := &MusicService{}
	_, err := unconfigured.SearchHeadphones(ctx, "hd650")
	assert.ErrorIs(t, err, musicerr.HeadphoneEQUnavailable())

	src := &fakeHeadphoneEQ{indexErr: errors.New("github down")}
	svc := &MusicService{}
	svc.SetHeadphoneEQ(src)
	_, err = svc.SearchHeadphones(ctx, "hd650")
	assert.ErrorIs(t, err, musicerr.HeadphoneEQUnavailable())

	src.indexErr = nil
	src.list = []autoeq.Headphone{{Name: "HD 650", Path: "a/HD 650"}}
	got, err := svc.SearchHeadphones(ctx, "hd650")
	require.NoError(t, err)
	assert.Len(t, got, 1, "a failed download isn't remembered")

	// Expired: the download fails, the old list stays in use.
	svc.headphones.expires = time.Now().Add(-time.Second)
	src.indexErr = errors.New("github down")
	got, err = svc.SearchHeadphones(ctx, "hd650")
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, 3, src.downloads)
	_, err = svc.SearchHeadphones(ctx, "hd650")
	require.NoError(t, err)
	assert.Equal(t, 3, src.downloads, "no new try right after a failure")
}

func TestMusicService_HeadphoneProfile(t *testing.T) {
	ctx := context.Background()
	src := &fakeHeadphoneEQ{list: []autoeq.Headphone{{Name: "HD 650", Path: "oratory1990/over-ear/HD 650"}}}
	svc := &MusicService{}
	svc.SetHeadphoneEQ(src)

	p, err := svc.HeadphoneProfile(ctx, "oratory1990/over-ear/HD 650")
	require.NoError(t, err)
	assert.Equal(t, -6.0, p.Preamp)

	_, err = svc.HeadphoneProfile(ctx, "../../etc/passwd")
	assert.ErrorIs(t, err, musicerr.HeadphoneNotFound(), "only listed paths are downloaded")

	src.profileErr = autoeq.ErrNotFound
	_, err = svc.HeadphoneProfile(ctx, "oratory1990/over-ear/HD 650")
	assert.ErrorIs(t, err, musicerr.HeadphoneNotFound())

	src.profileErr = errors.New("timeout")
	_, err = svc.HeadphoneProfile(ctx, "oratory1990/over-ear/HD 650")
	assert.ErrorIs(t, err, musicerr.HeadphoneEQUnavailable())
}
