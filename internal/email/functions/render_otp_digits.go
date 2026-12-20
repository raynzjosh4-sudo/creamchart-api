package functions

import (
	"fmt"
	"html"
	"strings"
)

func RenderOTPDigitBoxes(code string) string {
	var cells strings.Builder
	for _, ch := range code {
		safeCh := html.EscapeString(string(ch))
		cells.WriteString(fmt.Sprintf(
			`<td align="center" style="padding:0 4px;">
               <div style="width:44px;height:54px;line-height:54px;border-radius:10px;background-color:#16161C;border:1.5px solid #FACD11;color:#FFFFFF;font-size:24px;font-weight:900;text-align:center;font-family:'SFMono-Regular',Consolas,'Liberation Mono',Menlo,monospace;">%s</div>
             </td>`,
			safeCh,
		))
	}
	return fmt.Sprintf(
		`<table role="presentation" cellspacing="0" cellpadding="0" border="0" align="center" style="margin:0 auto;"><tr>%s</tr></table>`,
		cells.String(),
	)
}
