package media

import "os/exec"


func PlayAudio(audioFilepath string) {
  cmd:= exec.Command("ffplay", "-nodisp", "-autoexit", audioFilepath)
  cmd.Start()
}

func PlayMessageNotification(){
  PlayAudio("ui/media/new-notification.mp3")
}
