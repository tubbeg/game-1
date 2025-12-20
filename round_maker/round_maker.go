components {
  id: "round_maker"
  component: "/round_maker/round_maker.script"
}
embedded_components {
  id: "round_factory"
  type: "collectionfactory"
  data: "prototype: \"/round_maker/round.collection\"\n"
  ""
}
