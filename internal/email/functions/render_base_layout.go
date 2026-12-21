package functions

import (
	"fmt"
	"html"
)

const (
	creamchartHeroBannerURL    = "https://mrcynipmpismyneyhdwh.supabase.co/storage/v1/object/public/email/Gemini_Generated_Image_69057b7ff994ed71.jpeg"
	creamchartWelcomeBannerURL = "https://mrcynipmpismyneyhdwh.supabase.co/storage/v1/object/public/email/Gemini_Generated_Image_d543685af7513786.jpeg"
)

func RenderBaseLayout(preheader string, statusBadge string, bodyHTML string) string {
	return RenderBaseLayoutWithBanner(preheader, statusBadge, creamchartHeroBannerURL, bodyHTML)
}

func RenderBaseLayoutWithBanner(preheader string, statusBadge string, bannerURL string, bodyHTML string) string {
	safePreheader := html.EscapeString(preheader)
	safeBadge := html.EscapeString(statusBadge)
	if bannerURL == "" {
		bannerURL = creamchartHeroBannerURL
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <meta name="color-scheme" content="dark" />
  <title>creamchart</title>
</head>
<body style="margin:0;padding:0;background-color:#050507;color:#FFFFFF;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;-webkit-font-smoothing:antialiased;">
  <div style="display:none;max-height:0;overflow:hidden;opacity:0;mso-hide:all;">%s</div>
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background-color:#050507;padding:28px 12px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="max-width:600px;background-color:#0E0E12;border:1px solid #26262E;border-radius:20px;overflow:hidden;box-shadow:0 16px 40px rgba(0,0,0,0.65);">
          <!-- Top Brand Bar -->
          <tr>
            <td style="padding:18px 28px;background-color:#0A0A0D;border-bottom:1px solid #1E1E24;">
              <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0">
                <tr>
                  <td align="left" style="vertical-align:middle;">
                    <span style="display:inline-block;width:28px;height:28px;line-height:28px;border-radius:8px;background-color:#FACD11;color:#000000;font-weight:900;font-size:15px;text-align:center;vertical-align:middle;">&#9835;</span>
                    <span style="font-size:20px;font-weight:900;letter-spacing:-0.4px;color:#FFFFFF;vertical-align:middle;padding-left:8px;">cream<span style="color:#FACD11;">chart</span></span>
                  </td>
                  <td align="right" style="vertical-align:middle;">
                    <span style="display:inline-block;padding:5px 12px;border-radius:999px;background-color:rgba(250,205,17,0.12);border:1px solid rgba(250,205,17,0.35);color:#FACD11;font-size:11px;font-weight:800;letter-spacing:0.8px;text-transform:uppercase;">%s</span>
                  </td>
                </tr>
              </table>
            </td>
          </tr>

          <!-- Hero Banner Image -->
          <tr>
            <td style="padding:0;background-color:#000000;border-bottom:2px solid #FACD11;">
              <img src="%s" alt="creamchart — Your Ultimate Music &amp; Audio Platform" width="600" style="display:block;width:100%%;max-width:600px;height:auto;border:0;outline:none;text-decoration:none;" />
            </td>
          </tr>

          <!-- Main Content -->
          <tr>
            <td style="padding:32px 28px 28px 28px;">
              %s
            </td>
          </tr>

          <!-- Support & Security Strip -->
          <tr>
            <td style="padding:18px 28px;background-color:#0A0A0D;border-top:1px solid #1E1E24;">
              <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0">
                <tr>
                  <td style="font-size:12px;line-height:19px;color:#9A9AA2;">
                    <strong style="color:#FFFFFF;">Security Notice:</strong> This is an automated transactional message for your creamchart account.<br/>
                    If you didn't request this email, you can safely ignore it — your account remains secure.
                  </td>
                </tr>
              </table>
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td align="center" style="padding:16px 28px 22px 28px;background-color:#070709;font-size:11px;line-height:16px;color:#6E6E77;">
              &copy; creamchart &bull; Your Ultimate Music &amp; Audio Platform
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, safePreheader, safeBadge, bannerURL, bodyHTML)
}
