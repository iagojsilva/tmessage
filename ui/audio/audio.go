package audio

import "os/exec"


func Play(audioFilepath string) {
  cmd:= exec.Command("ffplay", "-autoexit", audioFilepath)
  cmd.Start()
}

func PlayMessageNotification(){
  Play("ui/sound/new-notification.mp3")
}
