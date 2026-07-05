"""Apply Kaiyao logo and brand colors to lawer-app.pen and components.pen."""
import json
from pathlib import Path

DESIGN = Path(__file__).parent
LOGO = "./assets/kaiyao-logo.png"
BRAND = "北京凯耀律师事务所"
SYSTEM = "案件管理系统"


def logo_box(id: str, width: int, height: int, **kw):
    inner_w = max(width - 24, 1)
    inner_h = max(height - 24, 1)
    base = {
        "id": id,
        "type": "frame",
        "width": width,
        "height": height,
        "fill": "#FFFFFF",
        "cornerRadius": 8,
        "padding": 12,
        "layout": "vertical",
        "justifyContent": "center",
        "alignItems": "center",
        "children": [
            {
                "id": f"{id}-img",
                "type": "frame",
                "width": inner_w,
                "height": inner_h,
                "fill": {"type": "image", "url": LOGO, "mode": "fit"},
            }
        ],
    }
    base.update(kw)
    return base


def patch_pen(data: dict) -> None:
    data["variables"].update(
        {
            "color.primary": {"type": "color", "value": "#1A2B56"},
            "color.primaryDark": {"type": "color", "value": "#141F45"},
            "color.accent": {"type": "color", "value": "#9E2127"},
            "color.sidebar": {"type": "color", "value": "#1A234E"},
            "color.sidebarDeep": {"type": "color", "value": "#141B3D"},
        }
    )

    login = data["children"][0]
    login_left = login["children"][0]

    login_left["children"][0] = box(
        "login-brand-block",
        layout="vertical",
        gap=12,
        children=[
            logo_box("login-logo", 300, 120),
            text("login-system-name", SYSTEM, fontSize=14, fill="#94A3B8"),
        ],
    )

    for node in walk(login):
        if node.get("id") == "login-copyright":
            node["content"] = f"© 2026 {BRAND}"
        if node.get("id") == "login-hint":
            node["content"] = f"请使用{BRAND}内网合规账号登录"

    dashboard = data["children"][1]
    sidebar = dashboard["children"][0]
    sidebar["children"][0] = box(
        "dash-brand",
        layout="vertical",
        gap=8,
        padding=[0, 0, 24, 0],
        children=[
            logo_box("dash-logo", 216, 80),
            text("dash-brand-sub", SYSTEM, fontSize=11, fill="#94A3B8"),
        ],
    )

    for node in walk(dashboard):
        if node.get("id") == "dash-page-title":
            node["content"] = f"{BRAND} · 工作台"


def patch_components(data: dict) -> None:
    data["variables"].update(
        {
            "color.primary": {"type": "color", "value": "#1A2B56"},
            "color.sidebar": {"type": "color", "value": "#1A234E"},
            "color.accent": {"type": "color", "value": "#9E2127"},
        }
    )
    sidebar = data["children"][0]
    sidebar["children"][0] = {
        "id": "sb-brand",
        "type": "frame",
        "layout": "vertical",
        "gap": 8,
        "padding": [0, 0, 24, 0],
        "children": [
            logo_box("sb-logo", 216, 80),
            text("sb-title", f"{BRAND} · {SYSTEM}", fontSize=12, fill="#94A3B8"),
        ],
    }


def box(id, **kw):
    return {"id": id, "type": "frame", **kw}


def text(id, content, **kw):
    return {"id": id, "type": "text", "content": content, **kw}


def walk(node):
    yield node
    for child in node.get("children", []):
        yield from walk(child)


def main():
    pen_path = DESIGN / "lawer-app.pen"
    pen = json.loads(pen_path.read_text(encoding="utf-8"))
    patch_pen(pen)
    pen_path.write_text(json.dumps(pen, ensure_ascii=False, indent=2), encoding="utf-8")
    print("Patched", pen_path)

    comp_path = DESIGN / "components.pen"
    comp = json.loads(comp_path.read_text(encoding="utf-8"))
    patch_components(comp)
    comp_path.write_text(json.dumps(comp, ensure_ascii=False, indent=2), encoding="utf-8")
    print("Patched", comp_path)


if __name__ == "__main__":
    main()
