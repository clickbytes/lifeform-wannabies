# Path transit

How long could a moving particle be seen before it settles? The model computes the residence time on a fully visible, straight projected path at constant positive speed. For length L in micrometres and speed v in micrometres per second, the duration is L/v seconds. A zero-length path gives zero time.

Run `python simulations/run.py` from the repository root. In the [example scenario](../arrival-example.json), an assumed 1,800 µm path and 1 µm/s speed give 1,800 s. The [camera model](../frame-capture/README.md) consumes this duration. Both values are illustrative. A field prediction needs measured paths and speeds for the same particles, along with information about focus and field boundaries.
