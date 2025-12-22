components {
  id: "mr"
  component: "/match_result/mr.gui"
}
components {
  id: "match_result"
  component: "/match_result/match_result.script"
}
embedded_components {
  id: "victory_sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/victory.wav\"\n"
  "gain: 0.3\n"
  ""
}
embedded_components {
  id: "defeat_sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/defeat.wav\"\n"
  "gain: 0.3\n"
  ""
}
