// Command rclone-sberdisk is rclone with the unofficial SberDisk backend
// built in. It behaves exactly like rclone; the extra remote type is
// "sberdisk":
//
//	rclone-sberdisk config create sberdisk sberdisk cookie "<Cookie header>"
//	rclone-sberdisk ls sberdisk:
package main

import (
	_ "github.com/rclone/rclone/backend/all" // every standard backend
	"github.com/rclone/rclone/cmd"
	_ "github.com/rclone/rclone/cmd/all" // every standard command
	_ "github.com/rclone/rclone/lib/plugin"

	_ "github.com/sergio-zerg/sberdisk-bridge/rclone/backend/sberdisk"
)

func main() {
	cmd.Main()
}
