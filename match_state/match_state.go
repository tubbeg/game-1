components {
  id: "match_state"
  component: "/match_state/match_state.script"
}
embedded_components {
  id: "factory"
  type: "factory"
  data: "prototype: \"/match_result/match_result.go\"\n"
  ""
}
embedded_components {
  id: "label"
  type: "label"
  data: "size {\n"
  "  x: 128.0\n"
  "  y: 32.0\n"
  "}\n"
  "color {\n"
  "  x: 0.2\n"
  "  y: 0.0\n"
  "}\n"
  "text: \"TARGET: 0\"\n"
  "font: \"/assets/fonts/rf.font\"\n"
  "material: \"/builtins/fonts/label-df.material\"\n"
  ""
  scale {
    x: 3.0
    y: 3.0
  }
}
