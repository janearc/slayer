# San Onofre operating plant: design in progress

Model units 2 and 3 as an operating coastal plant. Each unit has a
containment and a turbine building. Provide exterior views, plus cutaway
and close views of a reactor and its major internal components and a
turbine-generator assembly. The reactor must contain at least 2,000
actual modeled part instances. Count instances after expansion and report
their categories; triangles, pixels and unexpanded recipes are not parts.

The two units were Combustion Engineering pressurized-water reactors.
Each core held 217 fuel assemblies. Each unit had two steam generators.
The reinforced-concrete containments had cylindrical walls and
hemispherical roofs. Each unit also had a separate fuel-handling building
and turbine-generator building. Sources:

- https://newsroom.edison.com/stories/nuclear-plant-veterans-lead-safe-defueling-of-unit-2
- https://ia.cpuc.ca.gov/Environment/Info/aspen/sanonofre/sanonofre.htm
- https://s3.amazonaws.com/cms.ipressroom.com/339/files/20181/eieaug1_201802270527.pdf

## Representation to investigate

Use a static site with independently addressable buildings and reusable
reactor and turbine assemblies. Place both units from a shared design while
retaining their separate identities. The existing `gadget-assembly/v1`
recipe supports hierarchical parts, repeated instances and cutaway views;
check its actual expansion, instance identity and resource bounds before
choosing how to represent the reactor core. Vault catalogue identity and
renderer staging are separate; do not imply that a vault locket makes the
assembly render or edit itself.

Preserve real component groupings. The part-count floor is not a reason to
invent arbitrary pieces or count geometry triangles. Document which
dimensions, layouts and details are sourced and which are reconstructed.
The existing ship reactor exhibits are schematic sealed envelopes, not
evidence for the San Onofre reactor interior.

## Evidence still needed

- Operating-era site layout, building dimensions, elevations and photographs.
- Reactor vessel, core, coolant loop and containment interior references.
- Turbine-generator configuration, casing, rotor and auxiliary references.
- A checked instance inventory, material and mounting relationships, staged
  geometry, cutaway views and queued renders at useful scales.
- Native and queue performance for the expanded assembly.
