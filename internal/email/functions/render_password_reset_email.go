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
      <p style="margin:0 0 24px 0;font-size:15px;line-height:23px;color:#C4C4CC;">We received a request to reset your creamchart password. Enter the 6-digit security code below in the app to continue:</p>

      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background-color:#121217;border:1px solid #2A2A34;border-radius:16px;margin:0 0 20px 0;">
        <tr>
          <td style="padding:22px 16px;text-align:center;">
            <div style="font-size:11px;font-weight:800;letter-spacing:1.4px;text-transform:uppercase;color:#FACD11;margin-bottom:14px;">Password Reset Code</div>
            %s
            <div style="margin-top:16px;font-size:12px;color:#8E8E96;">Expires in <strong style="color:#FFFFFF;">10 minutes</strong> &bull; Never share this code</div>
          </td>
        </tr>
      </table>

      <p style="margin:0;font-size:13px;line-height:20px;color:#8E8E96;text-align:center;">If you didn't ask to reset your password, no action is needed.</p>
    `, digitBoxes)

	return types.EmailMessage{
		To:       to,
		Subject:  subject,
		HTMLBody: RenderBaseLayout(subject, "Security", body),
		TextBody: fmt.Sprintf("Reset your creamchart password.\n\nYour reset code is: %s\nExpires in 10 minutes.", code),
	}
}
