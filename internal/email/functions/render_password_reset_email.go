package functions

import (
	"creamchart-api/internal/email/types"
	"fmt"
)

func RenderPasswordResetEmail(to string, code string) types.EmailMessage {
	subject := fmt.Sprintf("%s is your creamchart password reset code", code)
	digitBoxes := RenderOTPDigitBoxes(code)

	body := fmt.Sprintf(`
      <h1 style="margin:0 0 10px 0;font-size:26px;font-weight:900;color:#FFFFFF;letter-spacing:-0.5px;">Reset Your Password</h1>
      <p style="margin:0 0 24px 0;font-size:15px;line-height:23px;color:#C4C4CC;">We received a request to reset your creamchart password. Enter the 6-digit security code below to continue:</p>

      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background-color:#121217;border:1px solid #2A2A34;border-radius:16px;margin:0 0 24px 0;">
        <tr>
          <td style="padding:22px 16px;text-align:center;">
            <div style="font-size:11px;font-weight:800;letter-spacing:1.4px;text-transform:uppercase;color:#FACD11;margin-bottom:14px;">Password Reset Code</div>
            %s
            <div style="margin-top:16px;font-size:12px;color:#8E8E96;">Expires in <strong style="color:#FFFFFF;">10 minutes</strong> &bull; Never share this code</div>
          </td>
        </tr>
      </table>

      <table role="presentation" cellspacing="0" cellpadding="0" border="0" align="center" style="margin:0 auto;">
        <tr>
          <td align="center" style="border-radius:999px;background-color:#FACD11;">
            <a href="https://www.creamchart.com" style="display:inline-block;padding:13px 28px;font-size:14px;font-weight:900;color:#000000;text-decoration:none;letter-spacing:0.2px;">Return to creamchart &rarr;</a>
          </td>
        </tr>
      </table>
    `, digitBoxes)

	return types.EmailMessage{
		To:       to,
		Subject:  subject,
		HTMLBody: RenderBaseLayout(subject, "Security", body),
		TextBody: fmt.Sprintf("Reset your creamchart password.\n\nYour reset code is: %s\nExpires in 10 minutes.", code),
	}
}
