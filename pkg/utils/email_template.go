package utils

import "fmt"

func MembershipConfirmationTemplate(name, packageName, email, phone string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <title>FGMI Membership Confirmation</title>
</head>
<body style="font-family: Arial, sans-serif; background-color: #f6f6f6; padding: 20px;">
  <div style="max-width: 600px; background: #ffffff; margin: auto; border-radius: 8px; overflow: hidden; box-shadow: 0 0 10px rgba(0,0,0,0.1);">
    <div style="background: #004aad; color: white; padding: 15px; text-align: center;">
      <h2>FGMI Membership Confirmation</h2>
    </div>
    <div style="padding: 20px;">
      <p>Hi <strong>%s</strong>,</p>
      <p>Thank you for registering as a member of <strong>FGMI</strong>.</p>
      <table style="width: 100%%; border-collapse: collapse; margin-top: 15px;">
        <tr>
          <td style="padding: 8px; border-bottom: 1px solid #ddd;">Membership Package</td>
          <td style="padding: 8px; border-bottom: 1px solid #ddd;"><strong>%s</strong></td>
        </tr>
        <tr>
          <td style="padding: 8px; border-bottom: 1px solid #ddd;">Registered Email</td>
          <td style="padding: 8px; border-bottom: 1px solid #ddd;">%s</td>
        </tr>
        <tr>
          <td style="padding: 8px; border-bottom: 1px solid #ddd;">WhatsApp Contact</td>
          <td style="padding: 8px; border-bottom: 1px solid #ddd;">%s</td>
        </tr>
      </table>
      <p style="margin-top: 20px;">Our team will contact you shortly with further details.</p>
      <p>Best regards,<br><strong>FGMI Team</strong></p>
    </div>
    <div style="background: #f0f0f0; color: #555; padding: 10px; text-align: center; font-size: 12px;">
      &copy; 2025 FGMI. All rights reserved.
    </div>
  </div>
</body>
</html>
`, name, packageName, email, phone)
}
