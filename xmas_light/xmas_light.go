components {
  id: "xmas_light"
  component: "/xmas_light/xmas_light.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"black\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/xmas_light/xmas_light.atlas\"\n"
  "}\n"
  ""
  scale {
    x: 4.0
    y: 4.0
  }
}
embedded_components {
  id: "sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/xmas_light.wav\"\n"
  "gain: 0.05\n"
  ""
}
