components {
  id: "counter"
  component: "/lumen_counter/counter.script"
}
embedded_components {
  id: "label"
  type: "label"
  data: "size {\n"
  "  x: 128.0\n"
  "  y: 32.0\n"
  "}\n"
  "color {\n"
  "  y: 0.0\n"
  "}\n"
  "text: \"LUMEN: 0\\n"
  "\"\n"
  "  \"\"\n"
  "font: \"/assets/fonts/rf.font\"\n"
  "material: \"/builtins/fonts/label-df.material\"\n"
  ""
  scale {
    x: 3.0
    y: 3.0
    z: 2.0
  }
}
