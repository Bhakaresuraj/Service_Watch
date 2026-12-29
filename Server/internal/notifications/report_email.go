package notifications

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
)

// BuildReportEmail generates subject, plain-text body, and styled HTML body.
func BuildReportEmail(
	userName, period string,
	since time.Time,
	rows []models.ServiceReportRow,
	frontendURL string,
) (subject, textBody, htmlBody string) {
	esc := html.EscapeString
	label := "Weekly"
	if period == "DAILY" {
		label = "Daily"
	} else if period == "TEST" {
		label = "Status Snapshot"
	}

	subject = fmt.Sprintf("[ServiceWatch] Your %s Report (%d services)", label, len(rows))

	var txt strings.Builder
	fmt.Fprintf(&txt, "Hello %s,\n\nHere is your %s ServiceWatch report (since %s):\n\n",
		userName, label, since.Format("02 Jan 2006, 15:04 MST"))

	var htmlRows strings.Builder
	for _, r := range rows {
		mlTxt := "ML: collecting data"
		mlHTML := `<span style="color:#64748b;font-size:12px;">Collecting data</span>`
		if r.MLRiskLevel != nil && r.MLFailureProb != nil {
			trend := "—"
			if r.MLLatencyTrend != nil {
				trend = *r.MLLatencyTrend
			}
			anoms := 0
			if r.MLAnomalyCount != nil {
				anoms = *r.MLAnomalyCount
			}
			riskColor := "#15803d"
			if *r.MLRiskLevel == "HIGH" {
				riskColor = "#b91c1c"
			} else if *r.MLRiskLevel == "MEDIUM" {
				riskColor = "#b45309"
			}
			mlTxt = fmt.Sprintf("ML Risk: %s (%.0f%%), Anomalies: %d, Trend: %s",
				*r.MLRiskLevel, *r.MLFailureProb*100, anoms, trend)
			mlHTML = fmt.Sprintf(`<strong style="color:%s;">%s (%.0f%%)</strong><br><span style="color:#64748b;font-size:12px;">%d anomalies · %s</span>`,
				riskColor, esc(*r.MLRiskLevel), *r.MLFailureProb*100, anoms, esc(trend))
		}

		fmt.Fprintf(&txt, "- %s (%s)\n  Status: %s | Uptime: %.1f%% (%d checks) | Avg: %.0f ms (Max %.0f ms) | Incidents: %d\n  %s\n\n",
			r.ServiceName, r.ServiceURL, r.CurrentStatus, r.UptimePercent,
			r.TotalChecks, r.AvgResponseMs, r.MaxResponseMs, r.IncidentsCount, mlTxt)

		statusColor := "#15803d"
		if r.CurrentStatus == "DOWN" {
			statusColor = "#b91c1c"
		} else if r.CurrentStatus == "UNKNOWN" {
			statusColor = "#b45309"
		}

		fmt.Fprintf(&htmlRows, `
		<tr>
			<td style="padding:10px;border-bottom:1px solid #e2e8f0;">
				<strong>%s</strong><br>
				<span style="color:#64748b;font-size:12px;">%s</span>
			</td>
			<td style="padding:10px;border-bottom:1px solid #e2e8f0;color:%s;font-weight:700;">%s</td>
			<td style="padding:10px;border-bottom:1px solid #e2e8f0;">%.1f%%<br><span style="color:#64748b;font-size:12px;">%d checks</span></td>
			<td style="padding:10px;border-bottom:1px solid #e2e8f0;">%.0f ms<br><span style="color:#64748b;font-size:12px;">max %.0f ms</span></td>
			<td style="padding:10px;border-bottom:1px solid #e2e8f0;">%d</td>
			<td style="padding:10px;border-bottom:1px solid #e2e8f0;">%s</td>
		</tr>`,
			esc(r.ServiceName), esc(r.ServiceURL),
			statusColor, esc(r.CurrentStatus),
			r.UptimePercent, r.TotalChecks,
			r.AvgResponseMs, r.MaxResponseMs,
			r.IncidentsCount,
			mlHTML,
		)
	}

	fmt.Fprintf(&txt, "Open dashboard: %s/dashboard\n\n- ServiceWatch", frontendURL)

	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html><body style="margin:0;padding:20px;background:#f1f5f9;font-family:'Segoe UI',Arial,sans-serif;color:#0f172a;">
  <div style="max-width:760px;margin:0 auto;background:#ffffff;border-radius:14px;overflow:hidden;border:1px solid #e2e8f0;">
    <div style="background:#2563eb;color:#ffffff;padding:20px 24px;">
      <div style="font-size:11px;letter-spacing:0.08em;font-weight:700;opacity:0.9;">SERVICEWATCH %s REPORT</div>
      <h2 style="margin:4px 0 0;font-size:21px;">Service Health & ML Summary</h2>
    </div>
    <div style="padding:22px 24px;">
      <p style="margin:0 0 14px;">Hello %s, here is how your monitored services performed since <strong>%s</strong>.</p>
      <table style="width:100%%;border-collapse:collapse;font-size:13px;text-align:left;">
        <thead>
          <tr style="background:#f8fafc;color:#475569;font-size:11px;text-transform:uppercase;">
            <th style="padding:10px;border-bottom:1px solid #cbd5e1;">Service</th>
            <th style="padding:10px;border-bottom:1px solid #cbd5e1;">Status</th>
            <th style="padding:10px;border-bottom:1px solid #cbd5e1;">Uptime</th>
            <th style="padding:10px;border-bottom:1px solid #cbd5e1;">Latency</th>
            <th style="padding:10px;border-bottom:1px solid #cbd5e1;">Incidents</th>
            <th style="padding:10px;border-bottom:1px solid #cbd5e1;">ML Prediction</th>
          </tr>
        </thead>
        <tbody>%s</tbody>
      </table>
      <div style="margin-top:20px;">
        <a href="%s/dashboard" style="display:inline-block;background:#2563eb;color:#ffffff;text-decoration:none;padding:10px 18px;border-radius:8px;font-weight:600;font-size:14px;">View Full Dashboard</a>
      </div>
      <p style="margin:22px 0 0;font-size:12px;color:#64748b;">Change report frequency (Daily / Weekly / Off) anytime in ServiceWatch Settings.</p>
    </div>
  </div>
</body></html>`, strings.ToUpper(label), esc(userName), since.Format("02 Jan 2006, 15:04 MST"), htmlRows.String(), esc(frontendURL))

	return subject, txt.String(), htmlBody
}