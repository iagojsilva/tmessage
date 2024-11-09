package media

import "os/exec"


func PlayAudio(audioFilepath string) {
  cmd:= exec.Command("ffplay", "-nodisp", "-autoexit", audioFilepath)
  cmd.Start()
}

func PlayMessageNotification(){
  PlayAudio("/home/iago/programming/tmessage/ui/media/new-notification.mp3")
}
