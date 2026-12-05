package http

import (
	"bytes"
	"html"

	"github.com/gin-gonic/gin"
)

// injectFlashToast adds a small dismissible notice to a rendered public card
// so visitors see the outcome of an enquiry, booking or unlock attempt. The
// card templates are ports of the Laravel views and never render flash
// messages themselves; without this the visitor gets no feedback at all.
func injectFlashToast(c *gin.Context, page []byte) []byte {
	f := popFlash(c)
	msg, bg := f.Success, "#059669"
	if f.Error != "" {
		msg, bg = f.Error, "#dc2626"
	}
	if msg == "" {
		return page
	}
	toast := []byte(`<div id="vc-toast" role="status" style="position:fixed;left:50%;bottom:24px;` +
		`transform:translateX(-50%);z-index:99999;max-width:92vw;background:` + bg + `;color:#fff;` +
		`padding:12px 18px;border-radius:12px;font:600 14px/1.4 system-ui,sans-serif;` +
		`box-shadow:0 10px 30px rgba(0,0,0,.25)">` + html.EscapeString(msg) + `</div>` +
		`<script>setTimeout(function(){var t=document.getElementById("vc-toast");` +
		`if(t){t.style.transition="opacity .4s";t.style.opacity="0";setTimeout(function(){t.remove()},400)}},6000)</script>`)
	i := bytes.LastIndex(page, []byte("</body>"))
	if i < 0 {
		return append(page, toast...)
	}
	out := make([]byte, 0, len(page)+len(toast))
	out = append(out, page[:i]...)
	out = append(out, toast...)
	return append(out, page[i:]...)
}
