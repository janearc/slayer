# Ferruccio quick start

Open a Slayer scene, move an object, and render your first image.

## Install and open a scene

On an Apple silicon Mac running macOS 13 or later, open the disk image
and drag Ferruccio to Applications. If macOS blocks the first launch,
see the [installation notes](howto-run-dis.md) on the disk image.

Ferruccio opens **Larson playground**. Choose **Larson camp** or
**Oakland Larson study** from **Examples** to try a more detailed scene.
The menu also lists the bundled golden sets. With `SLAYER_SETS` set to
a slayer-sets checkout, the menu includes scenes from that library.

To work on your own scene, choose **Open…** and select a Slayer set
YAML file. A set describes the scene's objects, lights, and cameras.

![Larson playground in the Solid working view. Orbit and Travel sit inside the viewport, with Move, Turn and Look below it.](quick-start-images/workspace.png)

## Make an edit

- Choose **Solid**, **Edges**, or **Wireframe**, then click an object or
  pick it by name from **Select…**. Choose **Move** or press **M** to drag
  it into place. Choose **Turn** or press **T** to rotate it.
- Choose **Look** or press **L** to inspect the scene. Scroll to approach
  or use **Orbit** and **Travel** to change the view.
- Press **Command-Z** to undo and **Command-Shift-Z** to redo. Choose
  **Source** to edit the YAML. Press **Command-S** or choose **Save** to
  save the scene. Ferruccio copies the imported models and their notices
  beside the YAML when you save Larson camp or the Oakland study.

**View details…** describes how Ferruccio stages the working view. In
Larson camp, the fire's light appears as a marker. To move the fire with
the logs, set `flame` and `campfire` to the same east and north
coordinates in **Source**. Use **Preview** to see the flames.

![Larson camp in the working view, with light markers on the saucer and campfire.](quick-start-images/larson-camp.png)

## Preview and render

Choose **Set render queue…** to set up rendering. The installed app can
start its own queue. To use an existing Azazel queue, select the folder
containing `queue.db` under **Settings** → **Render queue**.

Choose **Preview** to check the scene. The status tells you when the
new image is ready, even if an earlier image is still visible.

Choose **Render fully** to open **Render setup**. Review the size,
camera, samples per pixel and backend before choosing **Render**.
Start with a modest size while framing the scene. Choose **Stop**
to cancel a running job.

**Destination** starts at the **Render output** folder in **Settings**.
The default is `SLAYER_RENDERS` when set, otherwise `~/slayer/renders`.
Use **Choose…** to set a different destination for this still.

![Render setup shows the output size, camera, samples per pixel, backend, destination and estimated sample count before submission.](quick-start-images/render-setup.png)

Select **Rendered** in the viewport menu to inspect the finished image.
Choose **Show in Finder** to select its PNG. The render's `receipt.json`
is in the same folder.
