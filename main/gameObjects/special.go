components {
  id: "special"
  component: "/main/script/special.script"
}
components {
  id: "bullet_impact"
  component: "/assets/images/effect/bullet_impact.particlefx"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"effect2\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/assets/images/effect/effect.atlas\"\n"
  "}\n"
  ""
  position {
    y: 1.0
    z: 0.2
  }
  rotation {
    z: 0.70710677
    w: 0.70710677
  }
  scale {
    z: 0.98
  }
}
embedded_components {
  id: "collisionobject"
  type: "collisionobject"
  data: "type: COLLISION_OBJECT_TYPE_TRIGGER\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"special\"\n"
  "mask: \"enemy\"\n"
  "embedded_collision_shape {\n"
  "  shapes {\n"
  "    shape_type: TYPE_BOX\n"
  "    position {\n"
  "    }\n"
  "    rotation {\n"
  "    }\n"
  "    index: 0\n"
  "    count: 3\n"
  "  }\n"
  "  data: 5.5\n"
  "  data: 9.0\n"
  "  data: 0.5\n"
  "}\n"
  ""
}
