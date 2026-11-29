package files

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	_ "image/gif" // thumbnails
	"image/jpeg"
	_ "image/png" // thumbnails
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// HTTP for the apps (session cookie): upload, download, thumbnail.

func (s *Service) appFileProject(w http.ResponseWriter, r *http.Request) (string, bool) {
	pr, err := s.q.GetProject(r.Context(), r.PathValue("project"))
	if err != nil {
		http.Error(w, "no such project", http.StatusNotFound)
		return "", false
	}
	return pr.ID, true
}

// fileUpload: POST /v1/files/{project}/upload?name=, the body is the file. It lands in uploads/<date>/.
func (s *Service) Upload(w http.ResponseWriter, r *http.Request) {
	project, ok := s.appFileProject(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	name := path.Base(strings.ReplaceAll(strings.TrimSpace(r.URL.Query().Get("name")), "\\", "/"))
	if name == "" || name == "." || name == "/" || strings.HasPrefix(name, ".") {
		http.Error(w, "name is the file's name", http.StatusBadRequest)
		return
	}
	if r.ContentLength > fileMax {
		http.Error(w, "Files are up to "+sizeWord(fileMax), http.StatusRequestEntityTooLarge)
		return
	}
	day := time.Now().In(s.host.TimeZone(ctx)).Format("2006-01-02")
	p := s.freeName(ctx, project, "uploads/"+day+"/"+name)
	f, _, err := s.putFile(ctx, project, p, 0, http.MaxBytesReader(w, r.Body, fileMax+1), "human", "", "you")
	if err != nil {
		httpErr(w, err)
		return
	}
	id := ids.New("up")
	if err := s.q.AddUpload(ctx, store.AddUploadParams{ID: id, ProjectID: project, Path: f.Path}); err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"upload_id": id, "path": f.Path, "size": f.Size, "mime": Mime(f.Path)})
}

// fileBytes reads path at version v (0: the current one).
func (s *Service) fileBytes(ctx context.Context, project, p string, v int) ([]byte, time.Time, error) {
	var buf bytes.Buffer
	if v > 0 {
		if cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p}); err == nil && int(cur.Version) != v {
			old, err := s.q.GetFileVersion(ctx, store.GetFileVersionParams{ProjectID: project, Path: p, Version: int32(v)})
			if err != nil {
				return nil, time.Time{}, wire.Errf("not_found", "no such version")
			}
			err = s.blobs.Get(project, old.Blob, &buf)
			return buf.Bytes(), old.UpdatedAt.Time, err
		}
	}
	if err := s.readFile(ctx, project, nil, p, &buf); err != nil {
		return nil, time.Time{}, err
	}
	mod := time.Now()
	if f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p}); err == nil {
		mod = f.UpdatedAt.Time
	}
	return buf.Bytes(), mod, nil
}

// fileDownload: GET /v1/files/{project}/raw?path=&v=, with Range.
func (s *Service) Download(w http.ResponseWriter, r *http.Request) {
	project, ok := s.appFileProject(w, r)
	if !ok {
		return
	}
	p := r.URL.Query().Get("path")
	v, _ := strconv.Atoi(r.URL.Query().Get("v"))
	b, mod, err := s.fileBytes(r.Context(), project, p, v)
	if err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", Mime(p))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// A page or SVG someone wrote opens in a sandbox with no origin: it never runs as the app, with your session.
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": path.Base(p)}))
	http.ServeContent(w, r, path.Base(p), mod, bytes.NewReader(b))
}

// fileThumb: GET /v1/files/{project}/thumb?path=&v=, a JPEG that fits 132 px, for images.
func (s *Service) Thumb(w http.ResponseWriter, r *http.Request) {
	project, ok := s.appFileProject(w, r)
	if !ok {
		return
	}
	p := r.URL.Query().Get("path")
	if !strings.HasPrefix(Mime(p), "image/") {
		http.Error(w, "no thumbnail for this kind of file", http.StatusNotFound)
		return
	}
	v, _ := strconv.Atoi(r.URL.Query().Get("v"))
	b, _, err := s.fileBytes(r.Context(), project, p, v)
	if err != nil {
		httpErr(w, err)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		http.Error(w, "not an image this broker can read", http.StatusUnsupportedMediaType)
		return
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, shrink(img, thumbSide), &jpeg.Options{Quality: 80}); err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(out.Bytes())
}

// shrink scales img to fit side×side by averaging the pixels each output pixel covers.
func shrink(img image.Image, side int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return img
	}
	scale := float64(side) / float64(max(w, h))
	if scale > 1 {
		scale = 1
	}
	ow, oh := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := 0; y < oh; y++ {
		y0, y1 := b.Min.Y+y*h/oh, b.Min.Y+max((y+1)*h/oh, y*h/oh+1)
		for x := 0; x < ow; x++ {
			x0, x1 := b.Min.X+x*w/ow, b.Min.X+max((x+1)*w/ow, x*w/ow+1)
			var r, g, bl, a, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, ca := img.At(xx, yy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = uint8(r/n>>8), uint8(g/n>>8), uint8(bl/n>>8), uint8(a/n>>8)
		}
	}
	return out
}
