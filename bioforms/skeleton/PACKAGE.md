# bioforms/skeleton

rg search terms: skeleton, bones, joints, pose, pose clip, bind skin, skinning, Influence, Carry, Frame, Bone, Sweep, Centrum, Hand, ErrNoJoint, rigid skin, pose interpolation

**What it is.** An animal's bones: a tree of bones, each with a rest
place and thickness, jointed where the animal is jointed and posed by
turning joints. It knows no species; a maker lays out its bones and
binds its skin to them. It also holds bone forms (rod, blade, arc,
centrum, hand), skin binding (`Influence`, `Carry`) and pose clips.

**Where it sits.** Imported by `bioforms/assembly`, `set`, `vaults/human`,
`manufacture` and the birds, fishes, mammals,
pinnipeds, primates and whales packages. It leans on `maths` alone.

**Start reading at.** `skeleton.go` for the bone tree; `bind.go` and
`skin.go` for binding; `pose.go` and `POSE-CLIPS.md` for poses.

**Notes.** Reptile and sauropod makers do not import it (measured by
import lists).
