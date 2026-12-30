package header

import (
	"bytes"
	"fmt"

	"github.com/engmtcdrm/uncloak/internal/app"
	"github.com/engmtcdrm/uncloak/internal/styles"
)

// PrintHeader prints the header of the application.
func PrintHeader() {
	var buf bytes.Buffer

	fmt.Fprintln(&buf, styles.LightGreen(` __  __     __   __     ______     __         ______     ______     __  __`))
	fmt.Fprintln(&buf, styles.LightGreen(`/\ \/\ \   /\ "-.\ \   /\  ___\   /\ \       /\  __ \   /\  __ \   /\ \/ /`))
	fmt.Fprintln(&buf, styles.Green(`\ \ \_\ \  \ \ \-.  \  \ \ \____  \ \ \____  \ \ \/\ \  \ \  __ \  \ \  _"-.`))
	fmt.Fprintln(&buf, styles.MediumGreen(` \ \_____\  \ \_\\"\_\  \ \_____\  \ \_____\  \ \_____\  \ \_\ \_\  \ \_\ \_\`))
	fmt.Fprintln(&buf, styles.DarkGreen(`  \/_____/   \/_/ \/_/   \/_____/   \/_____/   \/_____/   \/_/\/_/   \/_/\/_/`))
	fmt.Fprintln(&buf, styles.LightGreen("   "+app.Version))
	fmt.Fprintln(&buf)
	fmt.Fprintln(&buf, app.ShortDesc)
	fmt.Fprintln(&buf, styles.MediumGreen(app.RepoURL))
	fmt.Fprintln(&buf)
	fmt.Print(buf.String())
}
