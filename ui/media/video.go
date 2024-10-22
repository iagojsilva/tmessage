package media

import "os/exec"

func PlayVideo(filepath string) {
  cmd:= exec.Command("ffplay", "-nodisp", filepath)
  cmd.Start()

  // This is needed only for me Iago
  cmd = exec.Command("xdotool", "key", "ctrl+space")
  cmd.Start()
}
