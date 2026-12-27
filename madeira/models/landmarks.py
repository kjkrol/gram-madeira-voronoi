# Funchal's landmarks, made in Blender and written beside this file, a Blender unit a metre, each
# on the plan the map draws it by, u along its length eastwards and v across it southwards, its
# origin the middle of its outline's box, so the window stands it where the map has it by its
# middle and its turn (cmd/window): a model heads along its u, which Blender has as -Y:
#   blender -b --python madeira/models/landmarks.py [-- name ...]
import math
import os
import random
import sys

import bpy
import numpy as np

HERE = os.path.dirname(os.path.abspath(__file__))

LIME = (244, 241, 232)
TUFF = [(150, 72, 62), (128, 60, 56), (178, 120, 110), (152, 142, 138), (106, 56, 52),
        (166, 96, 84)]
BASALT = [(84, 60, 56), (98, 78, 74), (112, 106, 104), (70, 52, 50), (92, 68, 62)]
MORTAR = (206, 190, 178)
DARK_MORTAR = (168, 156, 148)
TILE = (176, 88, 60)
DARK = (30, 24, 22)
GLASS = (44, 54, 66)
RED_STONE = (140, 66, 58)
RUBBLE = [(92, 84, 72), (78, 72, 64), (104, 96, 84), (66, 62, 58), (112, 100, 82)]
ASHLAR = [(122, 114, 100), (106, 100, 90), (134, 124, 108)]
CANTARIA = [(98, 98, 100), (112, 110, 110), (86, 86, 90), (122, 118, 114)]
OCHRE = (232, 172, 60)

# how many metres across and up an image of stones or of tiles is laid
SPAN = 3.2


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


# a material painted from an image of rows of (r, g, b) bytes, the first row its top
def pictured(name, rows, rough=0.8):
    a = np.asarray(rows, dtype=np.float32) / 255
    h, w = a.shape[0], a.shape[1]
    rgba = np.concatenate([a[:, :, :3], np.ones((h, w, 1), dtype=np.float32)], axis=2)
    img = bpy.data.images.new(name, w, h, alpha=True)
    img.pixels = np.flipud(rgba).ravel()
    img.file_format = "PNG"
    img.pack()
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    nodes, links = m.node_tree.nodes, m.node_tree.links
    shader = nodes["Principled BSDF"]
    shader.inputs["Roughness"].default_value = rough
    tex = nodes.new("ShaderNodeTexImage")
    tex.image = img
    tex.interpolation = "Closest"
    links.new(tex.outputs["Color"], shader.inputs["Base Color"])
    return m


# dressed blocks of several stones in courses, mortar between them, meeting side to side and
# top to bottom: n pixels a side, so many courses
def blocks(palette, n=128, courses=8, seed=7, mortar=MORTAR):
    rng = random.Random(seed)
    tall = n // courses
    rows = [[mortar] * n for _ in range(n)]
    for c in range(courses):
        x = rng.randrange(tall)
        start = x
        while x < start + n:
            wide = min(rng.choice([tall * 3 // 2, tall * 2, tall * 5 // 2]), start + n - x)
            if start + n - x - wide < tall:
                wide = start + n - x
            rgb = rng.choice(palette)
            tone = rng.uniform(0.9, 1.06)
            for dy in range(1, tall):
                for dx in range(1, wide):
                    grain = tone * rng.uniform(0.96, 1.04)
                    rows[c * tall + dy][(x + dx) % n] = tuple(
                        min(int(v * grain), 255) for v in rgb)
            x += wide
    return rows


# roof tiles in rows down a slope, each a channel's shade across: n pixels a side
def tiles(n=128, rows_=16, seed=3):
    rng = random.Random(seed)
    tall, wide = n // rows_, 8
    out = [[TILE] * n for _ in range(n)]
    for r in range(rows_):
        for k in range(n // wide):
            tone = rng.uniform(0.84, 1.08)
            for dy in range(tall):
                for dx in range(wide):
                    ridge = 0.8 + 0.25 * math.sin(math.pi * (dx + 0.5) / wide)
                    lip = 0.78 if dy == tall - 1 else 1.0
                    out[r * tall + dy][k * wide + dx] = tuple(
                        min(int(v * tone * ridge * lip), 255) for v in TILE)
    return out


# the spire's glazed tiles: squares of four colours in bands running aslant, the image laid
# over a side twice as tall as it is wide
def chequer(n=64, wide=4, tall=2):
    colours = [(222, 190, 96), (70, 130, 122), (236, 230, 212), (60, 92, 150)]
    return [[colours[((x // wide) + (y // tall)) % 4] for x in range(n)] for y in range(n)]


# a rose window: a ring of red stone, tracery of a paler one over the dark
def rose(n=64):
    out = []
    for y in range(n):
        row = []
        for x in range(n):
            dx, dy = (x + 0.5) / n - 0.5, (y + 0.5) / n - 0.5
            r, a = math.hypot(dx, dy), math.atan2(dy, dx)
            if r > 0.5:
                row.append(TUFF[1])
            elif r > 0.36:
                row.append(RED_STONE)
            elif r < 0.07 or abs(math.sin(4 * a)) * r < 0.035 or abs(r - 0.22) < 0.025 \
                    or abs(math.sin(8 * a)) * r < 0.02 and r > 0.22:
                row.append((216, 168, 150))
            else:
                row.append(DARK)
        out.append(row)
    return out


# a clock's face: a pale disc, ticks at its hours and two hands, on the stone
def clock(n=64):
    out = []
    for y in range(n):
        row = []
        for x in range(n):
            dx, dy = (x + 0.5) / n - 0.5, (y + 0.5) / n - 0.5
            r, a = math.hypot(dx, dy), math.atan2(dy, dx)
            tick = 0.36 < r < 0.43 and abs(math.sin(6 * a)) < 0.16
            hand = (abs(dx) < 0.025 and -0.3 < dy < 0.02) or (abs(dy) < 0.03 and 0 < dx < 0.22)
            if r > 0.48:
                row.append(BASALT[0])
            elif tick or hand or r > 0.45:
                row.append((40, 36, 34))
            else:
                row.append((236, 230, 214))
        out.append(row)
    return out


class Model:
    # under: how far under its floor the model's walls are carried on, for the ground falling
    # away under it
    def __init__(self, mid, under=0.0):
        bpy.ops.wm.read_factory_settings(use_empty=True)
        self.mid = mid
        self.under = under
        self.parts = {}

    # where the plan's point lies in the model
    def at(self, u, v, z=0.0):
        return (-(v - self.mid[1]), -(u - self.mid[0]), z)

    # the plan's way (du, dv, dz) in the model
    def way(self, d):
        return np.array((-d[1], -d[0], d[2] if len(d) > 2 else 0.0), dtype=float)

    def add(self, mat, points, uvs=None, toward=None):
        if toward is not None:
            p = [np.array(q, dtype=float) for q in points]
            n = np.zeros(3)
            for i in range(len(p)):
                n += np.cross(p[i], p[(i + 1) % len(p)])
            if np.dot(n, self.way(toward)) < 0:
                points = list(reversed(points))
                uvs = list(reversed(uvs)) if uvs is not None else None
        ps, fs, us = self.parts.setdefault(mat.name, ([], [], []))
        fs.append(tuple(range(len(ps), len(ps) + len(points))))
        ps.extend(points)
        us.append(uvs)
        self.mats = getattr(self, "mats", {})
        self.mats[mat.name] = mat

    # a flat face of points in the model, painted from mat: of an image where span says, the
    # image so many metres across and up, the face cut where it would run over the image's edge
    def face(self, mat, points, span=None, toward=None, below=False):
        if self.under and not below and max(q[2] for q in points) > 0.01:
            self.carried(mat, points, span, toward)
        if span is None:
            self.add(mat, points, toward=toward)
            return
        p = [np.array(q, dtype=float) for q in points]
        n = np.zeros(3)
        for i in range(len(p)):
            n += np.cross(p[i], p[(i + 1) % len(p)])
        n /= np.linalg.norm(n)
        if toward is not None and np.dot(n, self.way(toward)) < 0:
            p.reverse()
            n = -n
        up = np.array((0.0, 0.0, 1.0)) if abs(n[2]) < 0.999 else np.array((0.0, 1.0, 0.0))
        b = up - np.dot(up, n) * n
        b /= np.linalg.norm(b)
        t = np.cross(b, n)
        flat = [(float(np.dot(q, t)) / span, float(np.dot(q, b)) / span) for q in p]
        x0, y0 = math.floor(min(f[0] for f in flat)), math.floor(min(f[1] for f in flat))
        x1, y1 = math.ceil(max(f[0] for f in flat)), math.ceil(max(f[1] for f in flat))
        o = p[0] - (flat[0][0] * t + flat[0][1] * b) * span
        for cx in range(x0, x1):
            for cy in range(y0, y1):
                piece = flat
                for axis, low, sign in ((0, cx, 1), (0, cx + 1, -1), (1, cy, 1), (1, cy + 1, -1)):
                    piece = clip(piece, axis, low, sign)
                    if len(piece) < 3:
                        break
                if len(piece) < 3 or area(piece) < 1e-6:
                    continue
                self.add(mat, [tuple(o + (f[0] * t + f[1] * b) * span) for f in piece],
                         [(min(max(f[0] - cx, 0), 1), min(max(f[1] - cy, 0), 1)) for f in piece])

    # the face's edges on the floor carried on under it, as the face looks
    def carried(self, mat, points, span, toward):
        p = [np.array(q, dtype=float) for q in points]
        n = np.zeros(3)
        for i in range(len(p)):
            n += np.cross(p[i], p[(i + 1) % len(p)])
        if toward is not None and np.dot(n, self.way(toward)) < 0:
            n = -n
        if math.hypot(n[0], n[1]) < 1e-6:
            return
        out = (-n[1], -n[0], 0.0)
        for i, a in enumerate(points):
            b = points[(i + 1) % len(points)]
            if abs(a[2]) < 1e-6 and abs(b[2]) < 1e-6 and math.dist(a, b) > 1e-3:
                self.face(mat, [(a[0], a[1], -self.under), (b[0], b[1], -self.under), b, a],
                          span, out, below=True)

    # a wall from the plan's a to b, from the height low to high, its face to the right of the
    # way from a to b on the map, the plan's v running down it
    def wall(self, mat, a, b, low, high, span=None):
        self.face(mat, [self.at(*a, low), self.at(*b, low), self.at(*b, high),
                        self.at(*a, high)], span, toward=(a[1] - b[1], b[0] - a[0], 0))

    # walls round the plan's ring, told with its inside to the left, and a flat lid over it
    # where lid names its paint
    def prism(self, mat, ring, low, high, span=None, lid=None, lid_span=None):
        for i, a in enumerate(ring):
            self.wall(mat, a, ring[(i + 1) % len(ring)], low, high, span)
        if lid is not None:
            self.face(lid, [self.at(*q, high) for q in ring], lid_span, toward=(0, 0, 1))

    # a box on the plan from (u0, v0) to (u1, v1), from low to high
    def box(self, mat, u0, v0, u1, v1, low, high, span=None, lid=None, lid_span=None):
        u0, u1, v0, v1 = min(u0, u1), max(u0, u1), min(v0, v1), max(v0, v1)
        self.prism(mat, [(u0, v0), (u0, v1), (u1, v1), (u1, v0)], low, high, span,
                   lid or mat, lid_span if lid else span)

    # a face through the plan's points with a height each, seen from the plan's way toward: a
    # roof's from above where none is told
    def slope(self, mat, points, span=None, toward=(0, 0, 1)):
        self.face(mat, [self.at(u, v, z) for u, v, z in points], span, toward)

    def export(self, name):
        for key, (ps, fs, us) in self.parts.items():
            mesh = bpy.data.meshes.new(key)
            mesh.from_pydata(ps, [], fs)
            if any(u is not None for u in us):
                layer = mesh.uv_layers.new(name="UVMap")
                for poly in mesh.polygons:
                    for k, loop in enumerate(poly.loop_indices):
                        if us[poly.index] is not None:
                            layer.data[loop].uv = us[poly.index][k]
            mesh.materials.append(self.mats[key])
            o = bpy.data.objects.new(key, mesh)
            bpy.context.scene.collection.objects.link(o)
        bpy.ops.export_scene.gltf(filepath=os.path.join(HERE, name + ".glb"),
                                  export_format="GLB", export_yup=True)
        print("%s: %d faces" % (name, sum(len(fs) for _, fs, _ in self.parts.values())))


def area(poly):
    return abs(sum(poly[i][0] * poly[(i + 1) % len(poly)][1]
                   - poly[(i + 1) % len(poly)][0] * poly[i][1] for i in range(len(poly)))) / 2


# poly cut to where its coordinate of that axis lies past low, the way sign says
def clip(poly, axis, low, sign):
    out = []
    for i, p in enumerate(poly):
        q = poly[(i + 1) % len(poly)]
        dp, dq = sign * (p[axis] - low), sign * (q[axis] - low)
        if dp >= 0:
            out.append(p)
        if (dp > 0 > dq) or (dp < 0 < dq):
            s = dp / (dp - dq)
            out.append((p[0] + (q[0] - p[0]) * s, p[1] + (q[1] - p[1]) * s))
    return out


# an arch's outline in a wall's own plane: from its foot at -wide/2 up its jamb, over its head
# and down to wide/2, pointed where pointed says, round where not
def arch(wide, tall, pointed, steps=5):
    spring = tall - (wide * 0.72 if pointed else wide / 2)
    pts = [(-wide / 2, 0.0), (-wide / 2, spring)]
    for k in range(1, 2 * steps):
        s = k / (2 * steps)
        if pointed:
            x = -wide / 2 + wide * s
            rise = 1 - abs(2 * s - 1) ** 1.6
            pts.append((x, spring + (tall - spring) * rise))
        else:
            a = math.pi * (1 - s)
            pts.append((wide / 2 * math.cos(a), spring + wide / 2 * math.sin(a)))
    pts += [(wide / 2, spring), (wide / 2, 0.0)]
    return pts


# an opening painted on a wall of the plan: an arch of the outline's points about the plan's
# point mid, at the height low, standing out of the wall by lift the way the plan's out points
def opening(m, mat, mid, out, low, wide, tall, pointed, lift=0.06):
    along = (-out[1], out[0])
    pts = []
    for x, z in arch(wide, tall, pointed):
        pts.append(m.at(mid[0] + along[0] * x + out[0] * lift,
                        mid[1] + along[1] * x + out[1] * lift, low + z))
    m.face(mat, pts, toward=out)


# an arched opening in a frame of stone: the frame's arch a little larger behind the dark one
def framed(m, frame, dark, mid, out, low, wide, tall, pointed, band=0.3):
    opening(m, frame, mid, out, low - 0.0, wide + 2 * band, tall + band, pointed, lift=0.05)
    opening(m, dark, mid, out, low, wide, tall, pointed, lift=0.1)


# a disc painted from the whole of its image on a wall of the plan, about mid at the height z
def disc(m, mat, mid, out, z, radius, lift=0.08):
    along = (-out[1], out[0])
    pts, uvs = [], []
    for k in range(16):
        a = 2 * math.pi * k / 16
        x, y = radius * math.cos(a), radius * math.sin(a)
        pts.append(m.at(mid[0] + along[0] * x + out[0] * lift,
                        mid[1] + along[1] * x + out[1] * lift, z + y))
        uvs.append((0.5 + 0.5 * math.cos(a), 0.5 + 0.5 * math.sin(a)))
    m.add(mat, pts, uvs, toward=out)


# a pyramid over the plan's box from (u0, v0) to (u1, v1), from low up to its tip at high, each
# side painted from the whole of its image where whole says
def pyramid(m, mat, u0, v0, u1, v1, low, high, whole=False, span=None):
    tip = ((u0 + u1) / 2, (v0 + v1) / 2, high)
    ring = [(u0, v0), (u0, v1), (u1, v1), (u1, v0)]
    for i, a in enumerate(ring):
        b = ring[(i + 1) % 4]
        pts = [m.at(*a, low), m.at(*b, low), m.at(*tip)]
        if whole:
            m.add(mat, pts, [(0, 0), (1, 0), (0.5, 1)], toward=(0, 0, 1))
        else:
            m.face(mat, pts, span, toward=(0, 0, 1))


# a hipped roof over the plan's box, its ridge along the longer side, from the eaves at low
# to the ridge at high
def hipped(m, mat, u0, v0, u1, v1, low, high, span):
    if u1 - u0 >= v1 - v0:
        h = (v1 - v0) / 2
        a, b = (u0 + h, (v0 + v1) / 2, high), (u1 - h, (v0 + v1) / 2, high)
        m.slope(mat, [(u0, v0, low), (u0, v1, low), a], span)
        m.slope(mat, [(u0, v1, low), (u1, v1, low), b, a], span)
        m.slope(mat, [(u1, v1, low), (u1, v0, low), b], span)
        m.slope(mat, [(u1, v0, low), (u0, v0, low), a, b], span)
    else:
        h = (u1 - u0) / 2
        a, b = ((u0 + u1) / 2, v0 + h, high), ((u0 + u1) / 2, v1 - h, high)
        m.slope(mat, [(u1, v0, low), (u0, v0, low), a], span)
        m.slope(mat, [(u0, v0, low), (u0, v1, low), b, a], span)
        m.slope(mat, [(u0, v1, low), (u1, v1, low), b], span)
        m.slope(mat, [(u1, v1, low), (u1, v0, low), a, b], span)


# the Sé, Funchal's cathedral of 1493 to 1517, on the map's outline of 59 m by 37 m, its length
# from its front in the west (u -33) to its apse: a nave over two aisles under lean-to roofs,
# its front's middle of red and grey tuff round a pointed portal and a rose window; a transept
# under a hipped roof; the chancel and its apse of five sides under a parapet with pinnacles;
# the tower north of the chancel, limed below, of dark stone above, battlemented round a
# clock's stage and a spire of glazed tiles in a chequer
def se():
    m = Model((-3.83, -1.12), under=4.0)
    lime = paint("lime", LIME)
    tuff = pictured("tuff", blocks(TUFF))
    basalt = pictured("basalt", blocks(BASALT, seed=11, mortar=DARK_MORTAR))
    roof = pictured("tiles", tiles())
    spire = pictured("spire", chequer())
    rosette = pictured("rose", rose())
    face = pictured("clock", clock())
    dark, glass = paint("dark", DARK), paint("glass", GLASS, rough=0.3)
    red = paint("red-stone", RED_STONE)
    pale = paint("pale-stone", TUFF[2])

    west, cross, north, south = -33.1, 0.5, -12.0, 9.7
    nave_n, nave_s = -5.65, 3.35
    aisle, shoulder, eaves, ridge = 8.5, 11.5, 15.0, 18.6

    # the aisles, their fronts sloping up to the nave, and their lean-to roofs
    for out_v, in_v in ((north, nave_n), (south, nave_s)):
        side = -1 if out_v < in_v else 1
        m.wall(lime, *sorted([(west, out_v), (cross, out_v)], reverse=side < 0), 0, aisle)
        m.slope(lime, [(west, in_v, 0), (west, out_v, 0), (west, out_v, aisle),
                       (west, in_v, shoulder)], toward=(-1, 0))
        m.slope(roof, [(west, out_v, aisle), (cross, out_v, aisle), (cross, in_v, shoulder),
                       (west, in_v, shoulder)], SPAN)
        # a quoin of red stone at the front's corner and five windows in red frames
        m.box(red, west - 0.06, out_v + 0.06 * side, west + 0.7, out_v - 0.7 * side, 0,
              aisle + 0.02)
        for k in range(5):
            framed(m, red, glass, (west + 5.5 + k * 6.0, out_v), (0, side), 4.6, 0.9, 2.4, False)
    # the nave over them: its clerestory walls, its roof and the front's middle of tuff
    for v, side in ((nave_n, -1), (nave_s, 1)):
        m.wall(lime, *sorted([(west, v), (cross, v)], reverse=side < 0), shoulder, eaves)
    mid_v = (nave_n + nave_s) / 2
    m.slope(roof, [(west, nave_n, eaves), (cross, nave_n, eaves), (cross, mid_v, ridge),
                   (west, mid_v, ridge)], SPAN)
    m.slope(roof, [(cross, nave_s, eaves), (west, nave_s, eaves), (west, mid_v, ridge),
                   (cross, mid_v, ridge)], SPAN)
    front = west - 0.4
    m.slope(tuff, [(front, nave_s, 0), (front, nave_n, 0), (front, nave_n, eaves + 0.5),
                   (front, mid_v, ridge + 0.9), (front, nave_s, eaves + 0.5)], SPAN,
            toward=(-1, 0))
    for v, side in ((nave_n, -1), (nave_s, 1)):
        m.slope(tuff, [(front, v, 0), (west, v, 0), (west, v, eaves + 0.5),
                       (front, v, eaves + 0.5)], SPAN, toward=(0, side))
    m.slope(tuff, [(front, nave_n, eaves + 0.5), (west, nave_n, eaves + 0.5),
                   (west, mid_v, ridge + 0.9), (front, mid_v, ridge + 0.9)], SPAN)
    m.slope(tuff, [(west, nave_s, eaves + 0.5), (front, nave_s, eaves + 0.5),
                   (front, mid_v, ridge + 0.9), (west, mid_v, ridge + 0.9)], SPAN)
    # the string course, the portal's archivolts one inside another, the rose and the cross
    m.box(red, front - 0.25, nave_n - 0.2, front + 0.1, nave_s + 0.2, 9.6, 10.0)
    for k, (wide, tall, paint_) in enumerate(((5.6, 8.0, red), (4.8, 7.5, pale),
                                              (4.0, 7.0, red), (3.2, 6.5, dark))):
        opening(m, paint_, (front, mid_v), (-1, 0), 0, wide, tall, True, lift=0.05 + 0.04 * k)
    disc(m, rosette, (front, mid_v), (-1, 0), 13.4, 1.9)
    m.box(red, front - 0.1, mid_v - 0.12, front + 0.14, mid_v + 0.12, ridge + 0.9, ridge + 2.1)
    m.box(red, front - 0.1, mid_v - 0.45, front + 0.14, mid_v + 0.45, ridge + 1.5, ridge + 1.72)

    # the transept across, under its hipped roof, a tall window in each end
    t0, t1, tn, ts = 0.5, 11.6, -19.8, 17.6
    m.prism(lime, [(t0, tn), (t0, ts), (t1, ts), (t1, tn)], 0, eaves)
    hipped(m, roof, t0 - 0.3, tn - 0.3, t1 + 0.3, ts + 0.3, eaves, ridge, SPAN)
    for v, side in ((tn, -1), (ts, 1)):
        framed(m, red, glass, ((t0 + t1) / 2, v), (0, side), 6.0, 1.8, 5.0, False)
        for u in (t0, t1):
            m.box(red, u - 0.4, v - 0.4, u + 0.4, v + 0.4, 0, eaves + 0.02)

    # the chancel and its apse, a parapet round their flat roof, pinnacles at its corners
    apse = [(t1, -6.0), (t1, 4.2), (22.6, 4.2), (25.5, 1.4), (25.4, -3.1), (22.5, -6.0)]
    m.prism(lime, apse, 0, 13.0, lid=roof, lid_span=SPAN)
    m.prism(red, apse, 13.0, 13.9)
    for u, v in apse[2:]:
        m.box(red, u - 0.3, v - 0.3, u + 0.3, v + 0.3, 0, 14.2)
        pyramid(m, red, u - 0.3, v - 0.3, u + 0.3, v + 0.3, 14.2, 16.4)
    for (u0, v0), (u1, v1) in zip(apse[2:], apse[3:]):
        d = math.hypot(u1 - u0, v1 - v0)
        out = ((v1 - v0) / d, -(u1 - u0) / d)
        framed(m, red, glass, ((u0 + u1) / 2, (v0 + v1) / 2), out, 5.0, 1.0, 4.4, True)
    # the sacristy south of the chancel
    m.box(lime, t1, 4.2, 20.0, 9.6, 0, 7.0, lid=roof, lid_span=SPAN)

    # the tower: limed to its belfry between quoins of dark stone, the belfry of that stone,
    # two arches a side, battlements, the clock's stage and the spire
    u0, v0, u1, v1 = 12.0, -19.8, 20.4, -11.2
    m.box(lime, u0, v0, u1, v1, 0, 22.0)
    for u, du in ((u0, 1), (u1, -1)):
        for v, dv in ((v0, 1), (v1, -1)):
            m.box(basalt, u - 0.06 * du, v - 0.06 * dv, u + 1.0 * du, v + 1.0 * dv, 0, 22.0, SPAN)
    m.box(basalt, u0 - 0.06, v0 - 0.06, u1 + 0.06, v1 + 0.06, 22.0, 30.0, SPAN)
    mu, mv = (u0 + u1) / 2, (v0 + v1) / 2
    for out, mid in (((-1, 0), (u0 - 0.06, mv)), ((1, 0), (u1 + 0.06, mv)),
                     ((0, -1), (mu, v0 - 0.06)), ((0, 1), (mu, v1 + 0.06))):
        along = (-out[1], out[0])
        for s in (-1.9, 1.9):
            opening(m, dark, (mid[0] + along[0] * s, mid[1] + along[1] * s), out, 23.2, 1.5, 3.8,
                    False)
        disc(m, face, mid, out, 30.9, 1.6, lift=0.12)
    merlons = set()
    for k in (0, 1, 3, 4):
        du, dv = k * (u1 - u0 - 0.9) / 4, k * (v1 - v0 - 0.9) / 4
        merlons |= {(u0 + du, v0), (u0 + du, v1 - 0.9), (u0, v0 + dv), (u1 - 0.9, v0 + dv)}
    for u, v in sorted(merlons):
        m.box(basalt, u, v, u + 0.9, v + 0.9, 30.0, 31.2, SPAN)
        pyramid(m, basalt, u, v, u + 0.9, v + 0.9, 31.2, 31.9, span=SPAN)
    m.box(basalt, mu - 2.9, mv - 2.9, mu + 2.9, mv + 2.9, 30.0, 32.6, SPAN)
    m.box(basalt, mu - 3.1, mv - 3.1, mu + 3.1, mv + 3.1, 32.6, 32.9, SPAN)
    pyramid(m, spire, mu - 2.9, mv - 2.9, mu + 2.9, mv + 2.9, 32.9, 43.5, whole=True)
    m.box(red, mu - 0.08, mv - 0.08, mu + 0.08, mv + 0.08, 43.3, 46.0)
    m.export("se")


def signed(ring):
    return sum(ring[i][0] * ring[(i + 1) % len(ring)][1]
               - ring[(i + 1) % len(ring)][0] * ring[i][1] for i in range(len(ring))) / 2


# ring told with its inside to the left, as a prism takes it
def outward(ring):
    return list(ring) if signed(ring) < 0 else list(reversed(ring))


def between(a, b, s):
    return (a[0] + (b[0] - a[0]) * s, a[1] + (b[1] - a[1]) * s)


# the way out of the side of an outward ring from a to b, and the way along it
def sides(a, b):
    long = math.hypot(b[0] - a[0], b[1] - a[1])
    along = ((b[0] - a[0]) / long, (b[1] - a[1]) / long)
    return (-along[1], along[0]), along, long


# an outward ring drawn out by d metres, in where d is below nought, its corners mitred
def offset(ring, d):
    out = []
    for i, p in enumerate(ring):
        n0, _, _ = sides(ring[i - 1], p)
        n1, _, _ = sides(p, ring[(i + 1) % len(ring)])
        k = d / max(1 + n0[0] * n1[0] + n0[1] * n1[1], 0.3)
        out.append((p[0] + (n0[0] + n1[0]) * k, p[1] + (n0[1] + n1[1]) * k))
    return out


def circle(mid, radius, sides_=16):
    return outward([(mid[0] + radius * math.cos(2 * math.pi * k / sides_),
                     mid[1] + radius * math.sin(2 * math.pi * k / sides_))
                    for k in range(sides_)])


# a rampart round the plan's ring from low to high, its foot standing out by batter, of mat
# with dressed stones of quoin a quoin's width from every corner where quoin names its paint
def rampart(m, mat, ring, low, high, batter=0.0, span=None, quoin=None, quoin_span=None,
            quoin_wide=1.0):
    ring = outward(ring)
    foot = offset(ring, batter) if batter else ring
    for i, a in enumerate(ring):
        j = (i + 1) % len(ring)
        out, _, long = sides(a, ring[j])
        cuts = [(0.0, 1.0, mat, span)]
        if quoin is not None and long > 3 * quoin_wide:
            s = quoin_wide / long
            cuts = [(0.0, s, quoin, quoin_span), (s, 1 - s, mat, span),
                    (1 - s, 1.0, quoin, quoin_span)]
        for s, t, paint_, span_ in cuts:
            m.face(paint_, [m.at(*between(foot[i], foot[j], s), low),
                            m.at(*between(foot[i], foot[j], t), low),
                            m.at(*between(a, ring[j], t), high),
                            m.at(*between(a, ring[j], s), high)], span_,
                   toward=(out[0], out[1], 0.2))


# a floor over the plan's ring at the height z
def floor(m, mat, ring, z, span=None):
    m.face(mat, [m.at(u, v, z) for u, v in ring], span, toward=(0, 0, 1))


# a parapet along the plan's ring from low to high, thick metres deep inwards, left out along
# the sides skip counts from the outward ring's first
def parapet(m, mat, ring, low, high, thick=0.7, span=None, skip=()):
    ring = outward(ring)
    inner = offset(ring, -thick)
    for i, a in enumerate(ring):
        if i in skip:
            continue
        j = (i + 1) % len(ring)
        out, _, _ = sides(a, ring[j])
        m.face(mat, [m.at(*a, low), m.at(*ring[j], low), m.at(*ring[j], high), m.at(*a, high)],
               span, toward=(out[0], out[1], 0))
        m.face(mat, [m.at(*inner[i], low), m.at(*inner[j], low), m.at(*inner[j], high),
                     m.at(*inner[i], high)], span, toward=(-out[0], -out[1], 0))
        m.face(mat, [m.at(*a, high), m.at(*ring[j], high), m.at(*inner[j], high),
                     m.at(*inner[i], high)], span, toward=(0, 0, 1))


# merlons along the plan's ring, each wide metres long and thick deep, gap apart, from low to
# high, on the sides only counts where it is told
def merlons(m, mat, ring, low, high, thick=0.7, wide=2.2, gap=1.4, only=None, span=None):
    ring = outward(ring)
    for i, a in enumerate(ring):
        if only is not None and i not in only:
            continue
        out, along, long = sides(a, ring[(i + 1) % len(ring)])
        count = int((long - gap) // (wide + gap))
        start = (long - count * (wide + gap) + gap) / 2
        for k in range(count):
            s = start + k * (wide + gap)
            p = (a[0] + along[0] * s, a[1] + along[1] * s)
            q = (p[0] + along[0] * wide, p[1] + along[1] * wide)
            back = (-out[0] * thick, -out[1] * thick)
            m.prism(mat, outward([p, q, (q[0] + back[0], q[1] + back[1]),
                                  (p[0] + back[0], p[1] + back[1])]), low, high, span, lid=mat,
                    lid_span=span)


# a dome over a round of the plan about mid, from low up by rise
def dome(m, mat, mid, radius, low, rise, sides_=8):
    rings = [(radius, 0.0), (radius * 0.8, rise * 0.55), (radius * 0.42, rise * 0.9)]
    for k in range(sides_):
        a0, a1 = 2 * math.pi * k / sides_, 2 * math.pi * (k + 1) / sides_
        way = (math.cos((a0 + a1) / 2), math.sin((a0 + a1) / 2), 0.6)

        def at(ring, a):
            return m.at(mid[0] + ring[0] * math.cos(a), mid[1] + ring[0] * math.sin(a),
                        low + ring[1])
        for r0, r1 in zip(rings, rings[1:]):
            m.add(mat, [at(r0, a0), at(r0, a1), at(r1, a1), at(r1, a0)], toward=way)
        m.add(mat, [at(rings[-1], a0), at(rings[-1], a1), m.at(mid[0], mid[1], low + rise)],
              toward=way)


# a sentry box on a rampart's corner: a round of walls on a corbel under a dome and its
# finial, a slit each way, its floor at the height base
def guarita(m, wall, trim, dark, mid, base, radius=1.15, tall=2.3, rise=1.1):
    m.prism(trim, circle(mid, radius + 0.15, 8), base - 0.9, base - 0.6, lid=trim)
    m.prism(wall, circle(mid, radius, 8), base - 0.6, base + tall, lid=None)
    m.prism(trim, circle(mid, radius + 0.2, 8), base + tall, base + tall + 0.25, lid=trim)
    dome(m, wall, mid, radius, base + tall + 0.25, rise)
    m.box(trim, mid[0] - 0.09, mid[1] - 0.09, mid[0] + 0.09, mid[1] + 0.09,
          base + tall + rise, base + tall + rise + 0.8)
    for k in range(4):
        a = math.pi / 8 + math.pi * k / 2
        out = (math.cos(a), math.sin(a))
        opening(m, dark, (mid[0] + out[0] * radius * 0.93, mid[1] + out[1] * radius * 0.93), out,
                base + 0.9, 0.3, 0.9, False)


# a wall from the plan's a to b of whole bays, each the whole of mat's image about wide metres
# across and tall up, its face to the right of the way from a to b
def bays(m, mat, a, b, low, high, wide, tall):
    long = math.hypot(b[0] - a[0], b[1] - a[1])
    count, rows = max(1, round(long / wide)), max(1, round((high - low) / tall))
    for i in range(count):
        p, q = between(a, b, i / count), between(a, b, (i + 1) / count)
        for r in range(rows):
            z0 = low + (high - low) * r / rows
            z1 = low + (high - low) * (r + 1) / rows
            m.add(mat, [m.at(*p, z0), m.at(*q, z0), m.at(*q, z1), m.at(*p, z1)],
                  [(0, 0), (1, 0), (1, 1), (0, 1)], toward=(a[1] - b[1], b[0] - a[0], 0))


# a house on the plan's box from low: walls of whole bays to its eaves under a hipped roof
def house(m, mat, roof, u0, v0, u1, v1, low, eaves, ridge, wide=3.6, tall=3.6):
    ring = [(u0, v0), (u0, v1), (u1, v1), (u1, v0)]
    for i, a in enumerate(ring):
        bays(m, mat, a, ring[(i + 1) % 4], low, eaves, wide, tall)
    hipped(m, roof, u0 - 0.4, v0 - 0.4, u1 + 0.4, v1 + 0.4, eaves, ridge, SPAN)


# a wall's bay with a window in it: a frame of stone round dark glass and its bars, a sill
def window(wall, frame, n=64):
    out = []
    for y in range(n):
        row = []
        for x in range(n):
            inside = 22 <= x < 42 and 14 <= y < 48
            framed_ = 19 <= x < 45 and 11 <= y < 51
            bar = x in (31, 32) or y in (24, 25, 36, 37)
            if inside:
                row.append((226, 226, 220) if bar else GLASS)
            elif framed_ or (17 <= x < 47 and 51 <= y < 54):
                row.append(frame)
            else:
                row.append(wall)
        out.append(row)
    return out


# Fortaleza de São João Baptista do Pico, of the early seventeenth century, on the hill over
# the town: four bastions round a parade ground behind battered walls of dark rubble, dressed
# stone at their corners, merlons along their tops and a sentry box on each bastion's point;
# barracks limed under tiles within
def pico():
    m = Model((0.0, 0.0), under=10.0)
    rubble = pictured("rubble", blocks(RUBBLE, courses=16, seed=5, mortar=(96, 90, 80)))
    ashlar = pictured("ashlar", blocks(ASHLAR, courses=8, seed=9, mortar=(88, 82, 74)))
    yellow = paint("merlon", (222, 190, 108))
    earth = paint("earth", (124, 120, 88))
    dark = paint("dark", DARK)
    lime = pictured("limed", window(LIME, ASHLAR[1]))
    roof = pictured("tiles", tiles())
    ring = [(-28.0, -13.0), (-29.9, 13.8), (-33.2, 14.0), (-35.9, 31.1), (-18.5, 27.7),
            (-18.8, 23.5), (12.2, 18.2), (12.9, 21.5), (29.2, 27.5), (28.4, 10.5), (24.7, 9.3),
            (27.2, -15.2), (30.8, -15.1), (35.9, -31.1), (18.3, -29.0), (18.1, -25.6),
            (-19.6, -22.5), (-19.8, -25.7), (-35.4, -28.4), (-31.2, -13.0)]
    top, walk = 12.0, 11.0
    rampart(m, rubble, ring, 0.0, top, batter=1.8, span=2 * SPAN, quoin=ashlar, quoin_span=SPAN,
            quoin_wide=1.3)
    floor(m, earth, ring, walk)
    parapet(m, ashlar, ring, top - 0.1, top + 0.5, 0.9, SPAN)
    merlons(m, yellow, ring, top + 0.5, top + 1.5, 0.9, 2.4, 1.6)
    for tip in ((-35.9, 31.1), (29.2, 27.5), (35.9, -31.1), (-35.4, -28.4)):
        inward = (-tip[0] / math.hypot(*tip), -tip[1] / math.hypot(*tip))
        guarita(m, ashlar_plain(), ashlar_plain(), dark,
                (tip[0] + inward[0] * 0.6, tip[1] + inward[1] * 0.6), top + 0.5)
    house(m, lime, roof, -17.0, -19.0, 14.0, -11.5, walk, walk + 3.6, walk + 5.6)
    house(m, lime, roof, -24.0, -4.0, -15.5, 12.0, walk, walk + 3.6, walk + 5.4)
    house(m, lime, roof, 8.0, 2.0, 20.0, 12.5, walk, walk + 7.2, walk + 9.4)
    framed(m, ashlar, dark, (25.95, -3.0), (0.995, 0.1), 0.0, 3.0, 4.4, False)
    m.box(yellow, 2.0, -4.0, 2.2, -3.8, walk, walk + 12.0)
    m.export("pico")


# a plain paint of the dressed stone's mean, for what is too small for its courses
def ashlar_plain():
    name = "ashlar-plain"
    return bpy.data.materials.get(name) or paint(name, ASHLAR[0])


# Fortaleza de São Lourenço and the palace within it, the town's first fort grown from the
# sixteenth century on: limed walls on a battered foot, dark stone at their corners, two
# bastions and a pointed one between them towards the town, a round tower on the sea's side;
# the palace's wings of two storeys of windows round a court under hipped roofs
def lourenco():
    m = Model((0.0, 0.0), under=5.0)
    lime = paint("lime", LIME)
    stone = pictured("cantaria", blocks(CANTARIA, courses=8, seed=13, mortar=(150, 148, 144)))
    grey = paint("cantaria-plain", CANTARIA[0])
    paving = pictured("paving", blocks(CANTARIA, courses=16, seed=4, mortar=(120, 118, 114)))
    wall = pictured("palace", window(LIME, CANTARIA[1]))
    roof = pictured("tiles", tiles())
    dark = paint("dark", DARK)
    ring = [(-50.1, -23.2), (-25.4, -20.0), (-25.2, -13.4), (-7.3, -15.0), (-7.1, -20.1),
            (-11.7, -21.6), (1.3, -41.0), (15.8, -21.8), (11.5, -19.5), (11.6, -14.0),
            (29.6, -13.4), (29.4, -17.8), (50.1, -21.1), (45.8, -2.3), (40.9, -2.3),
            (41.2, 5.7), (40.9, 21.5), (43.2, 29.6), (37.6, 38.8), (-27.6, 36.2),
            (-27.8, 39.2), (-37.6, 39.0), (-37.5, 30.6), (-38.6, 21.8), (-34.9, 21.6),
            (-37.0, -0.8), (-42.5, -0.6)]
    top, walk = 8.2, 7.2
    rampart(m, lime, ring, 0.0, top, batter=0.9, quoin=stone, quoin_span=SPAN, quoin_wide=1.1)
    floor(m, paving, ring, walk, 2 * SPAN)
    parapet(m, lime, ring, top - 0.05, top + 0.9, 0.8)
    for tip in ((-50.1, -23.2), (1.3, -41.0), (50.1, -21.1)):
        inward = (-tip[0] / math.hypot(*tip), -tip[1] / math.hypot(*tip))
        guarita(m, lime, grey, dark, (tip[0] + inward[0] * 0.8, tip[1] + inward[1] * 0.8),
                top + 0.9)
    eaves, ridge = walk + 7.2, walk + 9.6
    for u0, v0, u1, v1 in ((-21.0, -11.0, 34.0, -2.5), (-21.0, -2.5, -8.0, 16.0),
                           (-35.0, 12.0, -21.0, 28.0), (-21.0, 16.0, 40.4, 28.0),
                           (32.0, 3.0, 40.4, 16.0), (37.0, -4.0, 40.4, 3.0)):
        house(m, wall, roof, u0, v0, u1, v1, walk, eaves, ridge)
    house(m, wall, roof, -38.2, 22.0, -28.0, 38.4, walk, eaves + 1.2, ridge + 1.6)
    tower = circle((41.2, 26.4), 5.2, 16)
    rampart(m, lime, tower, 0.0, 13.0, batter=0.5)
    floor(m, paving, tower, 12.2, 2 * SPAN)
    parapet(m, lime, tower, 13.0, 13.6, 0.6)
    merlons(m, lime, tower, 13.6, 14.5, 0.6, 1.0, 1.04)
    disc(m, grey, (41.2 + 5.2, 26.4), (1.0, 0.0), 9.6, 1.1, lift=0.1)
    turret = circle((1.7, 38.2), 3.3, 12)
    rampart(m, lime, turret, 0.0, top + 2.4, batter=0.4)
    for k, a in enumerate(circle((1.7, 38.2), 3.7, 12)):
        b = circle((1.7, 38.2), 3.7, 12)[(k + 1) % 12]
        m.slope(roof, [(a[0], a[1], top + 2.4), (b[0], b[1], top + 2.4),
                       (1.7, 38.2, top + 5.6)], SPAN)
    m.box(grey, 41.1, 26.3, 41.3, 26.5, 12.2, 21.0)
    framed(m, stone, dark, (-7.2, -17.5), (-1.0, 0.0), 0.0, 2.6, 4.0, False)
    m.export("lourenco")


# Fortaleza de São Tiago, of 1614 and after, on the shore east of the old town: batteries
# stepped one over another behind ochre walls trimmed in dark stone, a domed sentry box on
# every point, the governor's house of two storeys on the middle one
def tiago():
    m = Model((0.0, 0.0), under=6.0)
    ochre = paint("ochre", OCHRE)
    trim = pictured("trim", blocks(BASALT, courses=8, seed=21, mortar=DARK_MORTAR))
    red = paint("trim-plain", (112, 62, 56))
    paving = pictured("paving", blocks(CANTARIA, courses=16, seed=4, mortar=(120, 118, 114)))
    wall = pictured("house", window(OCHRE, (236, 232, 220)))
    roof = pictured("tiles", tiles())
    dark = paint("dark", DARK)
    west = [(-42.4, -17.5), (-30.9, -16.6), (-30.9, -11.5), (-13.0, -10.2), (-13.0, 7.9),
            (-38.1, 2.4), (-40.9, -0.2), (-42.4, -3.8)]
    main = [(-13.0, -10.2), (-1.9, -9.4), (13.8, -8.4), (37.5, -7.1), (41.5, -1.9), (40.0, 1.6),
            (42.8, 5.1), (31.6, 12.6), (28.4, 11.1), (14.3, 22.7), (13.0, 23.5), (-11.1, 24.1),
            (-13.0, 7.9)]
    high = [(-2.5, -14.9), (5.2, -25.2), (14.0, -11.8), (13.8, -8.4), (11.0, 0.5), (-3.0, 0.5),
            (-1.9, -9.4)]
    for ring, top in ((west, 6.0), (main, 9.0), (high, 12.5)):
        rampart(m, ochre, ring, 0.0, top, batter=0.1 * top, quoin=trim, quoin_span=SPAN,
                quoin_wide=0.9)
        floor(m, paving, ring, top - 0.9, 2 * SPAN)
        parapet(m, ochre, ring, top - 0.05, top + 0.25, 0.8)
        parapet(m, red, offset(outward(ring), 0.06), top - 0.35, top - 0.05, 0.9)
        merlons(m, ochre, ring, top + 0.25, top + 0.95, 0.8, 2.6, 1.3)
    for tip, base in (((-42.0, -18.0), 6.0), ((-38.9, 2.2), 6.0), ((-10.9, 24.8), 9.0),
                      ((13.5, 23.2), 9.0), ((5.2, -24.4), 12.5), ((42.0, 5.0), 9.0)):
        guarita(m, ochre, red, dark, tip, base + 0.25)
    house(m, wall, roof, -36.0, -8.8, -19.5, -0.8, 5.1, 9.0, 10.8, 3.4, 3.9)
    house(m, wall, roof, 14.5, -5.5, 33.0, 6.5, 8.1, 15.3, 17.5)
    house(m, wall, roof, -9.5, 8.0, 8.5, 18.0, 8.1, 11.7, 13.6)
    framed(m, trim, dark, (-7.5, -9.9), (0.07, -1.0), 0.0, 2.6, 4.0, False)
    m.export("tiago")


MADE = {"se": se, "pico": pico, "lourenco": lourenco, "tiago": tiago}

if __name__ == "__main__":
    names = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else list(MADE)
    for name in names:
        MADE[name]()
