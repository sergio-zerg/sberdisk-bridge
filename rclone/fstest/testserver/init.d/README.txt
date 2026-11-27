rclone's test suite (`fstests`) looks for this folder to find scripts that start
test servers. SberDisk needs none: the tests start an in-memory fake of the
service themselves (see `backend/sberdisk/sberdisk_test.go`).
