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
			`<td align="center" valign="middle" width="38" height="46" style="width:38px;height:46px;border-radius:10px;background-color:#16161C;border:1.5px solid #FACD11;color:#FFFFFF;font-size:21px;font-weight:900;text-align:center;vertical-align:middle;font-family:'SFMono-Regular',Consolas,'Liberation Mono',Menlo,monospace;">%s</td><td width="6" style="width:6px;font-size:0;line-height:0;">&nbsp;</td>`,
			safeCh,
		))
	}
	safeCode := html.EscapeString(code)
	return fmt.Sprintf(
		`<table role="presentation" cellspacing="0" cellpadding="0" border="0" align="center" style="margin:0 auto;border-collapse:separate;">
           <tr>%s</tr>
         </table>
         <div style="margin-top:16px;text-align:center;">
           <span style="display:inline-block;padding:8px 16px;border-radius:999px;background-color:#1B1B22;border:1px solid #30303B;font-size:12px;color:#A1A1AA;">
             Tap &amp; hold to copy: <strong style="color:#FACD11;font-size:14px;letter-spacing:2px;user-select:all;-webkit-user-select:all;font-family:'SFMono-Regular',Consolas,monospace;">%s</strong>
           </span>
         </div>`,
		cells.String(),
		safeCode,
	)
}
