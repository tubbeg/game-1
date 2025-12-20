components {
  id: "bell"
  component: "/bell/bell.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"christmas-bell-dummy\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/bell/bell.atlas\"\n"
  "}\n"
  ""
}
