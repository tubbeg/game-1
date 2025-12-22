components {
  id: "circuit_breaker"
  component: "/circuit_breaker/circuit_breaker.script"
}
components {
  id: "cb"
  component: "/circuit_breaker/cb.gui"
}
embedded_components {
  id: "flip_switch"
  type: "sprite"
  data: "default_animation: \"idle_switch\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/circuit_breaker/cb.atlas\"\n"
  "}\n"
  ""
  position {
    x: 4.0
    y: 22.0
  }
  scale {
    x: 4.0
    y: 4.0
  }
}
embedded_components {
  id: "wire"
  type: "sprite"
  data: "default_animation: \"idle_wire\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/circuit_breaker/cb.atlas\"\n"
  "}\n"
  ""
  position {
    x: -84.0
    y: -10.0
  }
  scale {
    x: 4.0
    y: 4.0
  }
}
embedded_components {
  id: "wire_sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/wire.wav\"\n"
  "gain: 0.1\n"
  "speed: 3.0\n"
  ""
}
embedded_components {
  id: "flip_sound"
  type: "sound"
  data: "sound: \"/assets/sound_effects/flip.wav\"\n"
  "gain: 0.1\n"
  ""
}
