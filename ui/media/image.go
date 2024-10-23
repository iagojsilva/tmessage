package media

import "os/exec"

func ShowImage(filepath string) {
  cmd := exec.Command("feh", "-F", filepath)
  cmd.Start()

  // This is needed only for me Iago
  cmd = exec.Command("xdotool", "key", "ctrl+space")
  cmd.Start()
}
