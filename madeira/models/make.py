# The game's own models, made in Blender and written beside this file, a Blender unit a metre:
# the pier and the guardrail its bridges are baked of, the way a bridge runs along Y, across it
# X (as gram's examples/board/streets makes its own); the walker is gram-madeira-square's.
#   blender -b --python madeira/models/make.py
import os

import bpy

HERE = os.path.dirname(os.path.abspath(__file__))

CONCRETE = (196, 194, 188)
STEEL = (168, 172, 176)


def linear(byte):
    c = byte / 255
    return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4


def paint(name, rgb, rough=0.8):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    shader = m.node_tree.nodes["Principled BSDF"]
    shader.inputs["Base Color"].default_value = (linear(rgb[0]), linear(rgb[1]), linear(rgb[2]), 1)
    shader.inputs["Roughness"].default_value = rough
    return m


# a block from low to high about a place, wide across the bridge and long along it
def block(low, high, wide, long, mat, at=(0, 0)):
    bpy.ops.mesh.primitive_cube_add(size=1, location=(at[0], at[1], (low + high) / 2))
    o = bpy.context.active_object
    o.scale = (wide, long, high - low)
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    o.data.materials.append(mat)
    return o


# a pier of today's viaducts under a carriageway 10 m wide, drawn out across to its deck's width
# and from the ground to its slab: two round columns 1.6 m across on a footing 0.8 m high, under
# a hammerhead cap 1.6 m deep, the cap's ends tapering, all of light grey concrete; the footing
# and the cap keep their height (the game's Baking.PierEnds), the columns are drawn out
def pier():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    concrete = paint("concrete", CONCRETE)
    block(0, 0.8, 8.4, 3.0, concrete)
    for x in (-2.4, 2.4):
        bpy.ops.mesh.primitive_cylinder_add(vertices=16, radius=0.8, depth=6.0,
                                            location=(x, 0, 3.8))
        bpy.context.active_object.data.materials.append(concrete)
    cap = block(6.8, 8.4, 9.6, 2.0, concrete)
    for v in cap.data.vertices:
        if v.co.z < 7.6 and abs(v.co.x) > 4:
            v.co.x *= 0.7
    export("pier")


# a stretch 4 m long of a guardrail of today's roads on a concrete kerb: the kerb 0.3 m high, two
# steel posts 2 m apart and a steel beam 0.3 m tall, its top 0.8 m over the deck
def rail():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    concrete, steel = paint("concrete", CONCRETE), paint("steel", STEEL, rough=0.4)
    block(0, 0.3, 0.35, 4.0, concrete)
    for at in (-1.0, 1.0):
        block(0.3, 0.8, 0.12, 0.15, steel, at=(0.05, at))
    block(0.5, 0.8, 0.08, 4.0, steel, at=(-0.06, 0))
    export("rail")


def export(name):
    bpy.ops.export_scene.gltf(filepath=os.path.join(HERE, name + ".glb"), export_format="GLB",
                              export_yup=True)


pier()
rail()
