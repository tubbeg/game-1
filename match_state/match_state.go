components {
  id: "match_state"
  component: "/match_state/match_state.script"
}
components {
  id: "target_counter"
  component: "/match_state/target_counter.gui"
}
embedded_components {
  id: "factory"
  type: "factory"
  data: "prototype: \"/match_result/match_result.go\"\n"
  ""
}
