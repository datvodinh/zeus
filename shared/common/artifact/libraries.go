package artifact

import "slices"

// Libraries are the files a page may load besides its own, by their path under /lib/, each with the SHA-256 its bytes
// must have (docs/product/artifacts.md, Pinned libraries). A file is fetched from the source once and kept only
// when its bytes match, so a page never reaches another host and a changed file on the source is never served.
var Libraries = map[string]string{
	"chart.js@4.6.3/dist/chart.umd.min.js":            "aa7281a46b2bee72d57d87f710ff7d4e085b6c44681b0eb79556dd2513c96ea8",
	"d3@7.9.2/dist/d3.min.js":                         "912111098ea99503a6f4967361d2bbdc9dbf58cf9c678c8e27e5b02d1a07f0c1",
	"three@0.187.0/build/three.module.min.js":         "49bfc58c4097915b4fcf08ed1ee245c0da687f02d35908f38266dbd3d5324ac2",
	"three@0.187.0/build/three.core.js":               "613e370f76638fdef83926642bf256dc9615684922de1ce1f63a8583e5d78578",
	"mermaid@12.4.1/dist/mermaid.min.js":              "9b5293fd4b93ee841010d1089147c585d2a29a7f9605070d2a0d8d3c32f90820",
	"marked@18.4.2/lib/marked.umd.js":                 "ea991c98719f156fce04f95081916679f274f1e5c54ae37f33df69daf162b70e",
	"papaparse@5.7.2/papaparse.min.js":                "d2009fd09efaec312e3174c4b6c91ea9b6bf7896cab171de79794d535cb1910a",
	"@tailwindcss/browser@4.3.5/dist/index.global.js": "2d0753619d37bb4452761b874ffc6ae6429e9e051eb26f44c5ac83c7362fc7b1",
}

// LibraryPaths are the pinned files' addresses on a page's own host, in order.
func LibraryPaths() []string {
	out := make([]string, 0, len(Libraries))
	for p := range Libraries {
		out = append(out, "/lib/"+p)
	}
	slices.Sort(out)
	return out
}
