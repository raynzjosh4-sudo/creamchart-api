package functions

import (
	"creamchart-api/internal/email/types"
	"fmt"
	"html"
)

func RenderWelcomeEmail(to string, username string) types.EmailMessage {
	display := username
	if display == "" {
		display = "Artist"
	}
	safeName := html.EscapeString(display)
	subject := "Welcome to creamchart — Your Digital Music Vault is ready"

	body := fmt.Sprintf(`
      <h1 style="margin:0 0 10px 0;font-size:26px;font-weight:900;color:#FFFFFF;letter-spacing:-0.5px;">Welcome to creamchart, %s!</h1>
      <p style="margin:0 0 22px 0;font-size:15px;line-height:23px;color:#C4C4CC;">Your <strong style="color:#FACD11;">Digital Music Vault</strong> is live. Explore independent music, share your tracks, and build your audience from one place.</p>

      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background-color:#15140D;border:1px solid #3F3612;border-radius:16px;margin:0 0 20px 0;">
        <tr>
          <td style="padding:20px 22px;">
            <div style="font-size:12px;font-weight:800;letter-spacing:1.2px;text-transform:uppercase;color:#FACD11;margin-bottom:12px;">Inside Your Account</div>
            <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0">
              <tr>
                <td style="padding:6px 0;font-size:14px;line-height:20px;color:#E5E5EA;">&#9835;&nbsp; <strong style="color:#FFFFFF;">Publish Music &amp; Videos</strong> — upload tracks, reels, and photos.</td>
              </tr>
              <tr>
                <td style="padding:6px 0;font-size:14px;line-height:20px;color:#E5E5EA;">&#9654;&nbsp; <strong style="color:#FFFFFF;">Offline Library Ready</strong> — play your local songs anytime.</td>
              </tr>
              <tr>
                <td style="padding:6px 0;font-size:14px;line-height:20px;color:#E5E5EA;">&#9733;&nbsp; <strong style="color:#FFFFFF;">Channels &amp; Chat</strong> — connect directly with artists and fans.</td>
              </tr>
            </table>
          </td>
        </tr>
      </table>

      <p style="margin:0;font-size:13px;line-height:20px;color:#8E8E96;text-align:center;">Open the <strong style="color:#FFFFFF;">creamchart</strong> app anytime to start sharing.</p>
    `, safeName)

	return types.EmailMessage{
		To:       to,
		Subject:  subject,
		HTMLBody: RenderBaseLayoutWithBanner(subject, "Welcome", creamchartWelcomeBannerURL, body),
		TextBody: fmt.Sprintf("Welcome to creamchart, %s!\n\nYour Digital Music Vault is ready.", display),
	}
}
