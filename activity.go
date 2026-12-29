package main

import (
	"encoding/json"
	"fmt"
	"html"
	"log"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Item struct {
	URL     string    `json:"html_url"`
	Created time.Time `json:"created_at"`
	PR      struct {
		Merged time.Time `json:"merged_at"`
	} `json:"pull_request"`
}

func main() {
	var svg, links strings.Builder
	fmt.Fprint(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 860 326" width="860" height="326" font-family="monospace">
<rect width="860" height="326" rx="16" fill="#11152b"/>
<text x="26" y="36" fill="#e1eaff" font-size="19" font-weight="bold">Recent open source activity</text>
<path fill="#ff9bc5" d="M782 20h6v6h6v6h-6v6h-6v-6h-6v-6h6z"/><path fill="#82cfff" d="M813 14h5v6h6v5h-6v6h-5v-6h-6v-5h6z"/>
`)
	valid := regexp.MustCompile(`^https://github.com/([a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+)/(pull|issues)/([0-9]+)$`)
	for i, q := range []string{"is:pr is:merged", "is:pr is:open", "is:issue"} {
		label := []string{"Merged", "Open PRs", "Issues"}[i]
		color := []string{"#c6a0ff", "#9de4b0", "#85cbff"}[i]
		order := "created"
		if i == 0 {
			order = "updated"
		}
		cmd := exec.Command("gh", "api", "-X", "GET", "search/issues", "-f", "q=author:Chuan81 is:public "+q, "-f", "sort="+order, "-f", "order=desc", "-f", "per_page=100")
		cmd.Stderr = os.Stderr
		data, err := cmd.Output()
		if err != nil {
			log.Fatal(err)
		}
		var result struct {
			Items      []Item
			Incomplete bool `json:"incomplete_results"`
		}
		if err = json.Unmarshal(data, &result); err != nil || result.Incomplete || result.Items == nil {
			log.Fatal("invalid or incomplete search ", err)
		}
		date := func(x Item) time.Time {
			if i == 0 {
				return x.PR.Merged
			}
			return x.Created
		}
		sort.SliceStable(result.Items, func(a, b int) bool { return date(result.Items[a]).After(date(result.Items[b])) })
		y := 78 + 86*i
		fmt.Fprintf(&svg, `<path stroke="#303858" d="M26 %dh808"/><rect x="26" y="%d" width="4" height="43" fill="%s"/><text x="45" y="%d" fill="%s" font-size="17" font-weight="bold">%s</text>`+"\n", y-24, y-3, color, y+24, color, label)
		fmt.Fprintf(&links, "**%s** · ", label)
		for j, x := range result.Items {
			if j == 3 {
				break
			}
			m := valid.FindStringSubmatch(x.URL)
			if m == nil || date(x).IsZero() {
				log.Fatal("missing public item metadata")
			}
			repo := m[1]
			if len(repo) > 20 {
				repo = repo[:19] + "…"
			}
			if j > 0 {
				links.WriteString(" · ")
			}
			fmt.Fprintf(&links, "[%s#%s](%s)", strings.Split(m[1], "/")[1], m[3], x.URL)
			fmt.Fprintf(&svg, `<text x="%d" y="%d" fill="#d8e3ff" font-size="16">%s</text><text x="%d" y="%d" fill="%s" font-size="15">#%s<tspan fill="#a5b1d3" dx="14">%s</tspan></text>`+"\n", 164+j*229, y+9, html.EscapeString(repo), 164+j*229, y+34, color, m[3], date(x).Format("2006-01-02"))
		}
		if len(result.Items) == 0 {
			links.WriteString("None")
		}
		links.WriteString("\n\n")
	}
	svg.WriteString("</svg>\n")
	b, err := os.ReadFile("README.md")
	if err != nil {
		log.Fatal(err)
	}
	pre, _, ok := strings.Cut(strings.ReplaceAll(string(b), "\r\n", "\n"), "<!-- activity:start -->")
	_, post, end := strings.Cut(strings.ReplaceAll(string(b), "\r\n", "\n"), "<!-- activity:end -->")
	if !ok || !end {
		log.Fatal("missing activity markers")
	}
	md := pre + "<!-- activity:start -->\n![Recent public contributions](assets/activity.svg)\n\n<details>\n<summary>Open contribution links</summary>\n\n" + links.String() + "</details>\n<!-- activity:end -->" + post
	if err = os.WriteFile("assets/activity.svg", []byte(svg.String()), 0644); err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile("README.md", []byte(md), 0644); err != nil {
		log.Fatal(err)
	}
}
