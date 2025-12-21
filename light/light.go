components {
  id: "light"
  component: "/light/light.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"black\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/light/light.atlas\"\n"
  "}\n"
  ""
  scale {
    x: 3.0
    y: 3.0
  }
}
