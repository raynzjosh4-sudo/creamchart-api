package functions

import (
	"creamchart-api/internal/email/types"
	"fmt"
)

func RenderOTPEmail(to string, code string, purpose string) types.EmailMessage {
	badge := "Email Verification"
	heading := "Verification Code Sent"
	subtitle := "We generated a 6-digit verification code for your email. Enter the code below in the creamchart app to verify and secure your account:"
	subject := fmt.Sprintf("%s is your creamchart verification code", code)

	if purpose == "login" {
		badge = "Sign-In Code"
		heading = "Sign in to creamchart"
		subtitle = "Enter the 6-digit login code below in the creamchart app to access your account:"
		subject = fmt.Sprintf("%s is your creamchart login code", code)
	}

	digitBoxes := RenderOTPDigitBoxes(code)
	body := fmt.Sprintf(`
      <h1 style="margin:0 0 10px 0;font-size:26px;font-weight:900;color:#FFFFFF;letter-spacing:-0.5px;">%s</h1>
      <p style="margin:0 0 24px 0;font-size:15px;line-height:23px;color:#C4C4CC;">%s</p>

      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background-color:#121217;border:1px solid #2A2A34;border-radius:16px;margin:0 0 24px 0;">
        <tr>
          <td style="padding:22px 16px;text-align:center;">
            <div style="font-size:11px;font-weight:800;letter-spacing:1.4px;text-transform:uppercase;color:#FACD11;margin-bottom:14px;">Your 6-Digit Code</div>
            %s
            <div style="margin-top:16px;font-size:12px;color:#8E8E96;">Expires in <strong style="color:#FFFFFF;">10 minutes</strong> &bull; One-time use only</div>
          </td>
        </tr>
      </table>

      <table role="presentation" cellspacing="0" cellpadding="0" border="0" align="center" style="margin:0 auto;">
        <tr>
          <td align="center" style="border-radius:999px;background-color:#FACD11;">
            <a href="https://www.creamchart.com" style="display:inline-block;padding:13px 28px;font-size:14px;font-weight:900;color:#000000;text-decoration:none;letter-spacing:0.2px;">Open creamchart &#10003;</a>
          </td>
        </tr>
      </table>
    `, heading, subtitle, digitBoxes)

	return types.EmailMessage{
		To:       to,
		Subject:  subject,
		HTMLBody: RenderBaseLayout(subject, badge, body),
		TextBody: fmt.Sprintf("%s\n\nYour creamchart verification code is: %s\nThis code expires in 10 minutes.", heading, code),
	}
}
