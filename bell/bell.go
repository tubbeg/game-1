components {
  id: "bell"
  component: "/bell/bell.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"bell_normal_idle\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/bell/bell.atlas\"\n"
  "}\n"
  ""
  scale {
    x: 2.0
    y: 2.0
  }
}
embedded_components {
  id: "factory"
  type: "factory"
  data: "prototype: \"/score/score.go\"\n"
  ""
}
embedded_components {
  id: "sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/bell.wav\"\n"
  "gain: 0.5\n"
  ""
}
