import json
from pathlib import Path

path = Path(__file__).parent / "lawer-app.pen"
data = json.loads(path.read_text(encoding="utf-8"))

data["variables"] = {
    "color.primary": {"type": "color", "value": "#2563EB"},
    "color.primaryDark": {"type": "color", "value": "#1D4ED8"},
    "color.sidebar": {"type": "color", "value": "#0F172A"},
    "color.sidebarDeep": {"type": "color", "value": "#050B24"},
    "color.surface": {"type": "color", "value": "#F5F7FA"},
    "color.card": {"type": "color", "value": "#FFFFFF"},
    "color.text": {"type": "color", "value": "#0F172A"},
    "color.muted": {"type": "color", "value": "#64748B"},
    "color.border": {"type": "color", "value": "#E2E8F0"},
    "color.warningBg": {"type": "color", "value": "#FFFBEB"},
    "color.danger": {"type": "color", "value": "#EF4444"},
    "color.success": {"type": "color", "value": "#10B981"},
    "color.warning": {"type": "color", "value": "#F59E0B"},
}


def text(id, content, **kw):
    return {"id": id, "type": "text", "content": content, **kw}


def box(id, **kw):
    return {"id": id, "type": "frame", **kw}


login = {
    "id": "page-login",
    "type": "frame",
    "name": "01-登录页 /login",
    "x": 0,
    "y": 0,
    "width": 1440,
    "height": 900,
    "fill": "#FFFFFF",
    "layout": "horizontal",
    "children": [
        box(
            "login-left",
            x=0,
            y=0,
            width=648,
            height=900,
            fill="$color.sidebarDeep",
            layout="vertical",
            padding=48,
            gap=24,
            children=[
                box(
                    "login-brand-row",
                    layout="horizontal",
                    gap=12,
                    alignItems="center",
                    children=[
                        box("login-logo", width=40, height=40, cornerRadius=20, fill="$color.primary"),
                        text("login-brand-name", "法律案件管理系统", fontSize=16, fontWeight=600, fill="#FFFFFF"),
                    ],
                ),
                box("login-hero-spacer", height=180),
                text("login-slogan", "以科技赋能正义", fontSize=36, fontWeight=700, fill="#FFFFFF"),
                text("login-values", "严谨 · 高效 · 绝对安全", fontSize=18, fontWeight=600, fill="$color.primary"),
                text(
                    "login-desc",
                    "面向律所内部案件协作，数据加密存储，\n关键操作全程审计，符合合规要求。",
                    fontSize=14,
                    fill="#94A3B8",
                ),
                box("login-footer-spacer", height=280),
                text("login-copyright", "© 2026 法律案件管理系统", fontSize=12, fill="#475569"),
            ],
        ),
        box(
            "login-right",
            x=648,
            y=0,
            width=792,
            height=900,
            fill="#FFFFFF",
            layout="vertical",
            justifyContent="center",
            alignItems="center",
            children=[
                box(
                    "login-form",
                    width=440,
                    layout="vertical",
                    gap=20,
                    padding=8,
                    children=[
                        text("login-welcome", "欢迎回来", fontSize=28, fontWeight=700, fill="$color.text"),
                        text("login-hint", "请使用工作邮箱与密码登录", fontSize=14, fill="$color.muted"),
                        box(
                            "login-field-email",
                            layout="vertical",
                            gap=8,
                            children=[
                                text("login-email-label", "邮箱 / 账号", fontSize=13, fill="$color.muted"),
                                box(
                                    "login-email",
                                    width=440,
                                    height=44,
                                    fill="#F1F5F9",
                                    cornerRadius=8,
                                    stroke={"fill": "$color.border", "thickness": 1},
                                ),
                            ],
                        ),
                        box(
                            "login-pwd-row",
                            layout="horizontal",
                            justifyContent="space_between",
                            width=440,
                            children=[
                                text("login-pwd-label", "登录密码", fontSize=13, fill="$color.muted"),
                                text("login-forgot", "忘记密码?", fontSize=13, fill="$color.primary"),
                            ],
                        ),
                        box(
                            "login-pwd",
                            width=440,
                            height=44,
                            fill="#F1F5F9",
                            cornerRadius=8,
                            stroke={"fill": "$color.border", "thickness": 1},
                        ),
                        box(
                            "login-notice",
                            width=440,
                            fill="$color.warningBg",
                            cornerRadius=8,
                            padding=14,
                            gap=8,
                            layout="horizontal",
                            alignItems="start",
                            stroke={"fill": "#FDE68A", "thickness": 1},
                            children=[
                                box(
                                    "login-notice-check",
                                    width=18,
                                    height=18,
                                    cornerRadius=4,
                                    stroke={"fill": "$color.primary", "thickness": 2},
                                ),
                                text(
                                    "login-notice-text",
                                    "敏感数据保护：当前为非内网环境，\n登录后将记录 IP 与操作审计日志。",
                                    fontSize=12,
                                    fill="#92400E",
                                ),
                            ],
                        ),
                        box(
                            "login-btn",
                            width=440,
                            height=48,
                            fill="$color.primary",
                            cornerRadius=8,
                            layout="vertical",
                            justifyContent="center",
                            alignItems="center",
                            children=[
                                text("login-btn-text", "安全登录", fontSize=16, fontWeight=600, fill="#FFFFFF")
                            ],
                        ),
                        box(
                            "login-footer-links",
                            width=440,
                            layout="horizontal",
                            justifyContent="space_between",
                            children=[
                                text("login-support", "技术支持：系统管理员", fontSize=12, fill="$color.muted"),
                                text("login-ca", "安全说明", fontSize=12, fill="$color.primary"),
                            ],
                        ),
                    ],
                ),
            ],
        ),
    ],
}


def nav_item(label, active=False):
    bg = "$color.primary" if active else "transparent"
    fg = "#FFFFFF" if active else "#94A3B8"
    fw = 600 if active else 400
    safe = label.replace(" ", "-")
    return box(
        f"nav-{safe}",
        width=224,
        height=40,
        fill=bg,
        cornerRadius=8,
        padding=[0, 12],
        layout="horizontal",
        alignItems="center",
        gap=10,
        children=[text(f"nav-t-{safe}", label, fontSize=14, fontWeight=fw, fill=fg)],
    )


def stat_card(id, title, value, color, icon_bg):
    return box(
        id,
        width=268,
        height=112,
        fill="$color.card",
        cornerRadius=12,
        stroke={"fill": "$color.border", "thickness": 1},
        padding=20,
        layout="horizontal",
        justifyContent="space_between",
        alignItems="center",
        children=[
            box(
                f"{id}-info",
                layout="vertical",
                gap=8,
                children=[
                    text(f"{id}-title", title, fontSize=13, fill="$color.muted"),
                    text(f"{id}-val", value, fontSize=28, fontWeight=700, fill=color),
                ],
            ),
            box(f"{id}-icon", width=48, height=48, cornerRadius=10, fill=icon_bg),
        ],
    )


def schedule_item(id, bar_color, time, tag, title, sub):
    return box(
        id,
        width=520,
        height=72,
        layout="horizontal",
        gap=12,
        alignItems="center",
        children=[
            box(f"{id}-bar", width=4, height=48, fill=bar_color, cornerRadius=2),
            box(
                f"{id}-body",
                layout="vertical",
                gap=4,
                children=[
                    box(
                        f"{id}-row1",
                        layout="horizontal",
                        gap=8,
                        children=[
                            text(f"{id}-time", time, fontSize=12, fill="$color.muted"),
                            text(f"{id}-tag", tag, fontSize=12, fontWeight=600, fill="$color.text"),
                        ],
                    ),
                    text(f"{id}-title", title, fontSize=14, fontWeight=600, fill="$color.text"),
                    text(f"{id}-sub", sub, fontSize=12, fill="$color.muted"),
                ],
            ),
        ],
    )


dashboard = {
    "id": "page-dashboard",
    "type": "frame",
    "name": "02-工作台 /dashboard",
    "x": 1600,
    "y": 0,
    "width": 1440,
    "height": 900,
    "fill": "$color.surface",
    "children": [
        box(
            "dash-sidebar",
            x=0,
            y=0,
            width=256,
            height=900,
            fill="$color.sidebar",
            layout="vertical",
            padding=20,
            gap=4,
            children=[
                box(
                    "dash-brand",
                    layout="horizontal",
                    gap=10,
                    alignItems="center",
                    padding=[0, 0, 24, 0],
                    children=[
                        box("dash-logo", width=36, height=36, cornerRadius=18, fill="$color.primary"),
                        box(
                            "dash-brand-text",
                            layout="vertical",
                            gap=2,
                            children=[
                                text("dash-brand-name", "法律案件", fontSize=14, fontWeight=600, fill="#FFFFFF"),
                                text("dash-brand-sub", "管理系统", fontSize=11, fill="#64748B"),
                            ],
                        ),
                    ],
                ),
                nav_item("首页仪表盘", True),
                nav_item("案件管理"),
                nav_item("客户管理"),
                nav_item("任务中心"),
                nav_item("文档管理"),
                nav_item("用户管理"),
                box("dash-sidebar-spacer", height=420),
                box(
                    "dash-user",
                    layout="horizontal",
                    gap=12,
                    alignItems="center",
                    padding=12,
                    children=[
                        box(
                            "dash-avatar",
                            width=40,
                            height=40,
                            cornerRadius=20,
                            fill="$color.primary",
                            layout="vertical",
                            justifyContent="center",
                            alignItems="center",
                            children=[text("dash-avatar-t", "管", fontSize=16, fontWeight=600, fill="#FFFFFF")],
                        ),
                        box(
                            "dash-user-info",
                            layout="vertical",
                            gap=2,
                            children=[
                                text("dash-user-name", "系统管理员", fontSize=13, fontWeight=600, fill="#FFFFFF"),
                                text("dash-user-dept", "admin", fontSize=11, fill="#64748B"),
                            ],
                        ),
                    ],
                ),
            ],
        ),
        box(
            "dash-main",
            x=256,
            y=0,
            width=1184,
            height=900,
            layout="vertical",
            padding=24,
            gap=20,
            children=[
                box(
                    "dash-topbar",
                    width=1136,
                    height=48,
                    layout="horizontal",
                    justifyContent="space_between",
                    alignItems="center",
                    children=[
                        box(
                            "dash-search",
                            width=480,
                            height=40,
                            fill="$color.card",
                            cornerRadius=20,
                            stroke={"fill": "$color.border", "thickness": 1},
                            padding=[0, 16],
                            layout="horizontal",
                            alignItems="center",
                            gap=8,
                            children=[
                                text("dash-search-ph", "搜索案件、客户、文档…", fontSize=14, fill="$color.muted")
                            ],
                        ),
                        box(
                            "dash-top-actions",
                            layout="horizontal",
                            gap=16,
                            alignItems="center",
                            children=[
                                text("dash-bell", "通知 3", fontSize=14),
                                text("dash-settings", "设置", fontSize=14),
                            ],
                        ),
                    ],
                ),
                text("dash-page-title", "工作台", fontSize=22, fontWeight=700, fill="$color.text"),
                box(
                    "dash-stats",
                    width=1136,
                    height=112,
                    layout="horizontal",
                    gap=16,
                    children=[
                        stat_card("stat-cases", "案件总数", "120", "$color.primary", "#EFF6FF"),
                        stat_card("stat-active", "进行中", "86", "$color.success", "#ECFDF5"),
                        stat_card("stat-overdue", "逾期任务", "5", "$color.danger", "#FEF2F2"),
                        stat_card("stat-today", "今日任务", "8", "$color.warning", "#FFFBEB"),
                    ],
                ),
                box(
                    "dash-content-row",
                    width=1136,
                    height=520,
                    layout="horizontal",
                    gap=20,
                    children=[
                        box(
                            "dash-schedule",
                            width=560,
                            height=520,
                            fill="$color.card",
                            cornerRadius=12,
                            stroke={"fill": "$color.border", "thickness": 1},
                            padding=20,
                            layout="vertical",
                            gap=16,
                            children=[
                                box(
                                    "dash-schedule-head",
                                    layout="horizontal",
                                    justifyContent="space_between",
                                    width=520,
                                    children=[
                                        text("dash-schedule-title", "今日庭审与关键时限", fontSize=16, fontWeight=600),
                                        text("dash-schedule-date", "2026-07-05", fontSize=13, fill="$color.muted"),
                                    ],
                                ),
                                schedule_item(
                                    "sch-1",
                                    "$color.danger",
                                    "09:30",
                                    "[开庭]",
                                    "某某合同纠纷案",
                                    "第三中级人民法院 · 待出庭",
                                ),
                                schedule_item(
                                    "sch-2",
                                    "$color.warning",
                                    "14:00",
                                    "[举证]",
                                    "劳动争议仲裁案",
                                    "举证期限今日截止",
                                ),
                                schedule_item(
                                    "sch-3",
                                    "$color.primary",
                                    "16:30",
                                    "[会议]",
                                    "团队协作会",
                                    "案件进展同步",
                                ),
                            ],
                        ),
                        box(
                            "dash-right-col",
                            width=556,
                            height=520,
                            layout="vertical",
                            gap=20,
                            children=[
                                box(
                                    "dash-quick",
                                    width=556,
                                    height=200,
                                    fill="$color.sidebar",
                                    cornerRadius=12,
                                    padding=20,
                                    layout="vertical",
                                    gap=12,
                                    children=[
                                        text("dash-quick-title", "高频快捷发起", fontSize=16, fontWeight=600, fill="#FFFFFF"),
                                        box(
                                            "dash-quick-btns",
                                            layout="horizontal",
                                            gap=12,
                                            children=[
                                                box(
                                                    "quick-case",
                                                    width=250,
                                                    height=100,
                                                    fill="#1E293B",
                                                    cornerRadius=10,
                                                    padding=16,
                                                    layout="vertical",
                                                    gap=6,
                                                    children=[
                                                        text("qc-t", "新建案件", fontSize=15, fontWeight=600, fill="#FFFFFF"),
                                                        text("qc-s", "录入案件基础信息", fontSize=12, fill="#94A3B8"),
                                                    ],
                                                ),
                                                box(
                                                    "quick-doc",
                                                    width=250,
                                                    height=100,
                                                    fill="#1E293B",
                                                    cornerRadius=10,
                                                    padding=16,
                                                    layout="vertical",
                                                    gap=6,
                                                    children=[
                                                        text("qd-t", "上传文档", fontSize=15, fontWeight=600, fill="#FFFFFF"),
                                                        text("qd-s", "关联案件并归档", fontSize=12, fill="#94A3B8"),
                                                    ],
                                                ),
                                            ],
                                        ),
                                    ],
                                ),
                                box(
                                    "dash-recent",
                                    width=556,
                                    height=300,
                                    fill="$color.card",
                                    cornerRadius=12,
                                    stroke={"fill": "$color.border", "thickness": 1},
                                    padding=20,
                                    layout="vertical",
                                    gap=12,
                                    children=[
                                        text("dash-recent-title", "最近访问文档", fontSize=16, fontWeight=600),
                                        box(
                                            "rf-1",
                                            layout="horizontal",
                                            justifyContent="space_between",
                                            width=516,
                                            children=[
                                                box(
                                                    "rf-1-l",
                                                    layout="vertical",
                                                    gap=2,
                                                    children=[
                                                        text("rf-1-case", "CASE-2026-000012", fontSize=11, fill="$color.primary"),
                                                        text("rf-1-name", "起诉状终稿.pdf", fontSize=14, fontWeight=500),
                                                    ],
                                                ),
                                                text("rf-1-time", "2 小时前", fontSize=12, fill="$color.muted"),
                                            ],
                                        ),
                                        box(
                                            "rf-2",
                                            layout="horizontal",
                                            justifyContent="space_between",
                                            width=516,
                                            children=[
                                                box(
                                                    "rf-2-l",
                                                    layout="vertical",
                                                    gap=2,
                                                    children=[
                                                        text("rf-2-case", "CASE-2026-000008", fontSize=11, fill="$color.primary"),
                                                        text("rf-2-name", "证据清单.xlsx", fontSize=14, fontWeight=500),
                                                    ],
                                                ),
                                                text("rf-2-time", "昨天", fontSize=12, fill="$color.muted"),
                                            ],
                                        ),
                                        box(
                                            "rf-3",
                                            layout="horizontal",
                                            justifyContent="space_between",
                                            width=516,
                                            children=[
                                                box(
                                                    "rf-3-l",
                                                    layout="vertical",
                                                    gap=2,
                                                    children=[
                                                        text("rf-3-case", "CASE-2026-000003", fontSize=11, fill="$color.primary"),
                                                        text("rf-3-name", "授权委托书.docx", fontSize=14, fontWeight=500),
                                                    ],
                                                ),
                                                text("rf-3-time", "3 天前", fontSize=12, fill="$color.muted"),
                                            ],
                                        ),
                                    ],
                                ),
                            ],
                        ),
                    ],
                ),
            ],
        ),
    ],
}

data["children"][0] = login
data["children"][1] = dashboard

path.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8")
print("Updated", path)
