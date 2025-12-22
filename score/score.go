components {
  id: "score"
  component: "/score/score.script"
}
embedded_components {
  id: "label"
  type: "label"
  data: "size {\n"
  "  x: 128.0\n"
  "  y: 32.0\n"
  "}\n"
  "color {\n"
  "  x: 0.722\n"
  "  y: 0.761\n"
  "  z: 0.725\n"
  "}\n"
  "text: \"Label\"\n"
  "font: \"/assets/fonts/rf.font\"\n"
  "material: \"/builtins/fonts/label-df.material\"\n"
  ""
}
embedded_components {
  id: "sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/counter.wav\"\n"
  "gain: 0.1\n"
  ""
}
embedded_components {
  id: "spawn_sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/spawn.wav\"\n"
  "gain: 0.1\n"
  ""
}
