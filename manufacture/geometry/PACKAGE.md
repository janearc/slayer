# manufacture/geometry

rg search terms: geometry helpers, Ball, Crown, Tube, Loft, Catmull, CatmullRom, FieldMesh, marching field, AreaNormals, Creased, winding, Enclosing, GrowBox, Triangle, indexed loft sides

**What it is.** Construction shared by unrelated model families:
spheres (`Ball`), boxes and crowns, tubes, lofts, Catmull-Rom
interpolation, area-weighted and creased normals, triangle winding,
bounding-box growth, and `FieldMesh` (a mesh from a scalar field with
an optional warp). Most functions are generic over a `Triangle` type.

**Where it sits.** Imported by `bioforms/assembly`, `bioforms/hair`,
`manufacture` and every animal and plant subpackage that builds a
skin. It leans on `maths`, `mesh`,
`scene/shape` and `scene/thing`. Not to be confused with `geom`, which
holds the `Vec3` and `Triangle` used by older kinds in `manufacture`.

**Start reading at.** `loft.go`; `normals.go`; `field.go`.

**Notes.** `ErrCut` begins "manufacture:", not "geometry:".
