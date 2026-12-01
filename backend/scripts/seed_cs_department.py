# -*- coding: utf-8 -*-
"""生成计算机系 2023 级培养方案数据：SQL + RAG 知识文档。"""
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MIGRATION = ROOT / "migrations" / "005_seed_cs_department.sql"
KNOW = ROOT / "docs" / "knowledge"
KNOW.mkdir(parents=True, exist_ok=True)

CATEGORIES = {
    2: "通识教育必修",
    3: "体育选项课",
    5: "创新创业类选修课",
    6: "公共艺术类选修课",
    7: "核心素养类选修课",
    9: "公共基础课",
    10: "专业基础必修",
    12: "专业必修",
    13: "专业选修",
    15: "综合实践",
    16: "专业实践",
}

# code, name, credits, nature(1必修 2选修), category_id
COURSES = [
    # 通识教育必修（39 学分）
    ("TH101", "思想道德与法治", 3, 1, 2),
    ("TH102", "中国近现代史纲要", 3, 1, 2),
    ("TH103", "马克思主义基本原理", 3, 1, 2),
    ("TH104", "毛泽东思想和中国特色社会主义理论体系概论", 3, 1, 2),
    ("TH105", "习近平新时代中国特色社会主义思想概论", 3, 1, 2),
    ("TH106", "形势与政策", 2, 1, 2),
    ("TH107", "军事理论", 2, 1, 2),
    ("TH108", "大学语文", 2, 1, 2),
    ("TH109", "大学生心理健康教育", 2, 1, 2),
    ("TH110", "职业生涯规划", 1, 1, 2),
    ("TH111", "就业指导", 1, 1, 2),
    ("TH112", "国家安全教育", 2, 1, 2),
    ("TH113", "劳动教育", 2, 1, 2),
    ("TH114", "计算机导论", 2, 1, 2),
    ("TH115", "大学英语（二）", 4, 1, 2),
    ("TH116", "大学英语（三）", 4, 1, 2),
    # 体育选项（3 学分）
    ("PE101", "体育", 1, 2, 3),
    ("PE102", "篮球", 1, 2, 3),
    ("PE103", "足球", 1, 2, 3),
    ("PE104", "羽毛球", 1, 2, 3),
    ("PE105", "乒乓球", 1, 2, 3),
    # 创新创业选修（1 学分）
    ("GE101", "创新创业基础", 1, 2, 5),
    ("GE104", "创新方法", 1, 2, 5),
    ("GE105", "创业管理", 1, 2, 5),
    # 公共艺术选修（2 学分）
    ("GE102", "公共艺术鉴赏", 2, 2, 6),
    ("GE106", "音乐鉴赏", 2, 2, 6),
    ("GE107", "美术鉴赏", 2, 2, 6),
    # 核心素养选修（6 学分）
    ("GE103", "核心素养导论", 2, 2, 7),
    ("GE108", "逻辑学导论", 2, 2, 7),
    ("GE109", "社会学概论", 2, 2, 7),
    ("GE110", "环境与可持续发展", 2, 2, 7),
    ("GE111", "中国传统文化", 2, 2, 7),
    # 公共基础（27 学分）
    ("MA101", "高等数学", 5, 1, 9),
    ("MA102", "线性代数", 3, 1, 9),
    ("EN101", "大学英语", 4, 1, 9),
    ("MA103", "概率论与数理统计", 3, 1, 9),
    ("PH101", "大学物理", 4, 1, 9),
    ("PH102", "大学物理实验", 1, 1, 9),
    ("MA104", "离散数学", 3, 1, 9),
    ("EN102", "英语听说", 2, 1, 9),
    ("MA105", "数学建模", 2, 1, 9),
    # 专业基础必修（16 学分）
    ("CS101", "程序设计基础", 4, 1, 10),
    ("CS102", "数据结构", 4, 1, 10),
    ("CS103", "计算机组成原理", 4, 1, 10),
    ("CS106", "面向对象程序设计", 4, 1, 10),
    # 专业必修（11 学分）
    ("CS104", "操作系统", 4, 1, 12),
    ("CS201", "数据库原理", 3, 1, 12),
    ("CS206", "编译原理", 4, 1, 12),
    # 专业选修（28 学分）
    ("CS105", "计算机网络", 3, 2, 13),
    ("CS202", "软件工程", 3, 2, 13),
    ("CS207", "人工智能导论", 3, 2, 13),
    ("CS208", "机器学习", 3, 2, 13),
    ("CS209", "深度学习", 3, 2, 13),
    ("CS210", "Web 应用开发", 3, 2, 13),
    ("CS211", "移动应用开发", 3, 2, 13),
    ("CS212", "信息安全", 3, 2, 13),
    ("CS213", "云计算", 3, 2, 13),
    ("CS214", "大数据技术", 3, 2, 13),
    ("CS215", "嵌入式系统", 3, 2, 13),
    ("CS216", "数字图像处理", 3, 2, 13),
    ("CS217", "自然语言处理", 3, 2, 13),
    ("CS218", "软件测试", 2, 2, 13),
    ("CS219", "项目管理", 2, 2, 13),
    ("CS220", "人机交互", 2, 2, 13),
    # 综合实践（6 学分）
    ("PR102", "综合实践", 1, 1, 15),
    ("PR103", "军训", 2, 1, 15),
    ("PR104", "社会实践", 2, 1, 15),
    ("PR105", "创新创业实践", 1, 1, 15),
    # 专业实践（26 学分）
    ("PR101", "专业实践", 2, 1, 16),
    ("PR106", "课程设计（程序设计）", 2, 1, 16),
    ("PR107", "课程设计（数据结构）", 2, 1, 16),
    ("PR108", "课程设计（数据库）", 2, 1, 16),
    ("PR109", "课程设计（操作系统）", 2, 1, 16),
    ("PR110", "课程设计（计算机网络）", 2, 1, 16),
    ("PR111", "专业实习", 6, 1, 16),
    ("PR112", "毕业设计", 8, 1, 16),
]

PREREQS = [
    ("CS102", "CS101"),
    ("CS103", "CS101"),
    ("CS106", "CS101"),
    ("CS104", "CS102"), ("CS104", "CS103"),
    ("CS201", "CS102"),
    ("CS206", "CS102"), ("CS206", "CS103"),
    ("CS105", "CS103"),
    ("CS202", "CS102"),
    ("CS207", "CS102"),
    ("CS208", "CS207"),
    ("CS209", "CS208"),
    ("CS210", "CS201"), ("CS210", "CS106"),
    ("CS211", "CS106"),
    ("CS212", "CS105"),
    ("CS213", "CS105"), ("CS213", "CS201"),
    ("CS214", "CS201"), ("CS214", "CS102"),
    ("CS215", "CS103"),
    ("CS216", "CS103"),
    ("CS217", "CS207"),
    ("CS218", "CS202"),
    ("CS219", "CS202"),
    ("CS220", "CS106"),
    ("PR106", "CS101"),
    ("PR107", "CS102"),
    ("PR108", "CS201"),
    ("PR109", "CS104"),
    ("PR110", "CS105"),
    ("PR111", "PR106"),
    ("PR112", "PR111"),
]

OFFERINGS = {
    "2023-2024-1": ["TH101", "TH106", "TH107", "TH108", "TH109", "TH110", "TH114", "MA101", "EN101", "CS101", "PE101"],
    "2023-2024-2": ["TH102", "TH103", "TH112", "TH113", "TH115", "MA102", "MA104", "PH101", "PH102", "CS102", "PE102", "GE104"],
    "2024-2025-1": ["TH104", "TH105", "TH111", "TH116", "MA103", "EN102", "CS103", "CS106", "PE103", "GE102", "GE103", "GE105", "GE106", "GE108"],
    "2024-2025-2": ["MA105", "CS104", "CS201", "CS105", "CS202", "PE104", "PE105", "GE107", "GE109", "GE110"],
    "2025-2026-1": ["CS206", "CS207", "CS208", "CS210", "CS212", "CS215", "PR106", "PR107", "GE111", "GE101"],
    "2025-2026-2": ["CS209", "CS211", "CS213", "CS214", "CS216", "CS217", "CS218", "PR108", "PR109", "PR101"],
    "2026-2027-1": ["CS219", "CS220", "PR110", "PR111", "PR103", "PR104", "PR102"],
    "2026-2027-2": ["PR112", "PR105"],
}

STUDENTS = [
    ("2323501", "李明", "2323501"),
    ("2323502", "王芳", "2323502"),
    ("2323503", "张伟", "2323503"),
]

RECORDS = {
    "2323501": [
        ("TH101", 85, "2023-2024-1", 1), ("TH106", 88, "2023-2024-1", 1),
        ("TH107", 90, "2023-2024-1", 1), ("TH108", 82, "2023-2024-1", 1),
        ("TH109", 86, "2023-2024-1", 1), ("TH110", 90, "2023-2024-1", 1),
        ("TH114", 95, "2023-2024-1", 1), ("MA101", 88, "2023-2024-1", 1),
        ("EN101", 84, "2023-2024-1", 1), ("CS101", 92, "2023-2024-1", 1),
        ("PE101", 90, "2023-2024-1", 1),
        ("TH102", 80, "2023-2024-2", 1), ("TH103", 78, "2023-2024-2", 1),
        ("TH112", 85, "2023-2024-2", 1), ("TH113", 90, "2023-2024-2", 1),
        ("TH115", 82, "2023-2024-2", 1), ("MA102", 85, "2023-2024-2", 1),
        ("MA104", 80, "2023-2024-2", 1), ("PH101", 75, "2023-2024-2", 1),
        ("PH102", 85, "2023-2024-2", 1), ("CS102", 88, "2023-2024-2", 1),
        ("PE102", 92, "2023-2024-2", 1),
        ("TH104", 85, "2024-2025-1", 1), ("TH105", 88, "2024-2025-1", 1),
        ("TH111", 90, "2024-2025-1", 1), ("TH116", 80, "2024-2025-1", 1),
        ("MA103", 78, "2024-2025-1", 1), ("EN102", 85, "2024-2025-1", 1),
        ("CS103", 82, "2024-2025-1", 1), ("CS106", 88, "2024-2025-1", 1),
        ("PE103", 90, "2024-2025-1", 1),
        ("CS201", 85, "2024-2025-2", 1), ("CS105", 80, "2024-2025-2", 1),
        ("CS202", 82, "2024-2025-2", 1), ("PE104", 88, "2024-2025-2", 1),
        ("CS207", 86, "2025-2026-1", 1), ("CS210", 84, "2025-2026-1", 1),
        ("PR106", 90, "2025-2026-1", 1), ("CS208", None, "2025-2026-1", 0),
    ],
    "2323502": [
        ("TH101", 92, "2023-2024-1", 1), ("TH106", 90, "2023-2024-1", 1),
        ("TH107", 88, "2023-2024-1", 1), ("TH108", 86, "2023-2024-1", 1),
        ("TH109", 90, "2023-2024-1", 1), ("TH110", 95, "2023-2024-1", 1),
        ("TH114", 98, "2023-2024-1", 1), ("MA101", 95, "2023-2024-1", 1),
        ("EN101", 90, "2023-2024-1", 1), ("CS101", 96, "2023-2024-1", 1),
        ("PE101", 92, "2023-2024-1", 1),
        ("TH102", 88, "2023-2024-2", 1), ("TH103", 85, "2023-2024-2", 1),
        ("TH112", 90, "2023-2024-2", 1), ("TH113", 92, "2023-2024-2", 1),
        ("TH115", 88, "2023-2024-2", 1), ("MA102", 92, "2023-2024-2", 1),
        ("MA104", 90, "2023-2024-2", 1), ("PH101", 85, "2023-2024-2", 1),
        ("PH102", 90, "2023-2024-2", 1), ("CS102", 94, "2023-2024-2", 1),
        ("PE102", 95, "2023-2024-2", 1),
        ("TH104", 90, "2024-2025-1", 1), ("TH105", 92, "2024-2025-1", 1),
        ("TH111", 95, "2024-2025-1", 1), ("TH116", 88, "2024-2025-1", 1),
        ("MA103", 90, "2024-2025-1", 1), ("EN102", 92, "2024-2025-1", 1),
        ("CS103", 90, "2024-2025-1", 1), ("CS106", 94, "2024-2025-1", 1),
        ("PE103", 95, "2024-2025-1", 1),
        ("MA105", 88, "2024-2025-2", 1), ("CS104", 92, "2024-2025-2", 1),
        ("CS201", 90, "2024-2025-2", 1), ("CS105", 88, "2024-2025-2", 1),
        ("CS202", 90, "2024-2025-2", 1), ("PE104", 96, "2024-2025-2", 1),
        ("CS206", 88, "2025-2026-1", 1), ("CS207", 92, "2025-2026-1", 1),
        ("CS208", 90, "2025-2026-1", 1), ("CS210", 92, "2025-2026-1", 1),
        ("CS212", 88, "2025-2026-1", 1), ("PR106", 92, "2025-2026-1", 1),
        ("PR107", 90, "2025-2026-1", 1), ("CS209", 90, "2025-2026-2", 1),
        ("CS211", 88, "2025-2026-2", 1), ("CS213", 86, "2025-2026-2", 1),
        ("PR108", 90, "2025-2026-2", 1), ("PR109", 88, "2025-2026-2", 1),
        ("CS217", None, "2026-2027-1", 0),
    ],
    "2323503": [
        ("TH101", 75, "2023-2024-1", 1), ("TH106", 80, "2023-2024-1", 1),
        ("TH107", 85, "2023-2024-1", 1), ("MA101", 72, "2023-2024-1", 1),
        ("EN101", 70, "2023-2024-1", 1), ("CS101", 80, "2023-2024-1", 1),
        ("PE101", 85, "2023-2024-1", 1),
        ("TH102", 68, "2023-2024-2", 2), ("TH103", 80, "2023-2024-2", 1),
        ("MA102", 78, "2023-2024-2", 1), ("CS102", 82, "2023-2024-2", 1),
        ("PE102", 88, "2023-2024-2", 1),
        ("TH104", 75, "2024-2025-1", 1), ("MA103", 70, "2024-2025-1", 1),
        ("CS103", 78, "2024-2025-1", 1), ("CS106", 80, "2024-2025-1", 1),
        ("CS201", 82, "2024-2025-2", 1), ("CS105", 76, "2024-2025-2", 1),
        ("CS202", 80, "2024-2025-2", 1), ("PR106", 85, "2025-2026-1", 1),
        ("CS207", None, "2025-2026-1", 0),
    ],
}


def q(s):
    return s.replace("'", "''")


def sql_value(v):
    if v is None:
        return "NULL"
    if isinstance(v, str):
        return "'" + q(v) + "'"
    return str(v)


def build_sql():
    lines = ["SET NAMES utf8mb4;", "USE course_planner;", ""]
    lines.append("-- 1. 课程库")
    lines.append("INSERT INTO course (code, name, credits, nature) VALUES")
    rows = [f"  ({sql_value(c)}, {sql_value(n)}, {cr}, {na})" for c, n, cr, na, _ in COURSES]
    lines.append(",\n".join(rows))
    lines.append("ON DUPLICATE KEY UPDATE name=VALUES(name), credits=VALUES(credits), nature=VALUES(nature), is_deleted=0;")
    lines.append("")

    lines.append("-- 2. 课程类别归属")
    lines.append("CREATE TEMPORARY TABLE seed_cc (code VARCHAR(32) PRIMARY KEY, category_id BIGINT NOT NULL) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;")
    lines.append("INSERT INTO seed_cc (code, category_id) VALUES")
    lines.append(",\n".join(f"  ({sql_value(c)}, {cat})" for c, _, _, _, cat in COURSES) + ";")
    lines.append("DELETE cc FROM course_category cc JOIN course c ON c.id=cc.course_id JOIN seed_cc s ON s.code=c.code;")
    lines.append("INSERT INTO course_category (course_id, category_id) SELECT c.id, s.category_id FROM course c JOIN seed_cc s ON s.code=c.code;")
    lines.append("")

    lines.append("-- 3. 先修关系")
    lines.append("CREATE TEMPORARY TABLE seed_prereq (course_code VARCHAR(32), prereq_code VARCHAR(32)) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;")
    lines.append("INSERT INTO seed_prereq (course_code, prereq_code) VALUES")
    lines.append(",\n".join(f"  ({sql_value(a)}, {sql_value(b)})" for a, b in PREREQS) + ";")
    lines.append("INSERT IGNORE INTO prerequisite (course_id, prereq_course_id) SELECT c.id, p.id FROM seed_prereq s JOIN course c ON c.code=s.course_code JOIN course p ON p.code=s.prereq_code;")
    lines.append("")

    lines.append("-- 4. 开课信息")
    lines.append("CREATE TEMPORARY TABLE seed_offering (code VARCHAR(32), semester VARCHAR(16)) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;")
    vals = []
    for sem, codes in OFFERINGS.items():
        for code in codes:
            vals.append(f"  ({sql_value(code)}, {sql_value(sem)})")
    lines.append("INSERT INTO seed_offering (code, semester) VALUES")
    lines.append(",\n".join(vals) + ";")
    lines.append("INSERT IGNORE INTO course_offering (course_id, semester) SELECT c.id, s.semester FROM seed_offering s JOIN course c ON c.code=s.code;")
    lines.append("")

    lines.append("-- 5. 测试学生（密码复用 2323500 的 123456 哈希）")
    lines.append("SET @pwd = (SELECT password_hash FROM user WHERE username='2323500' LIMIT 1);")
    lines.append("CREATE TEMPORARY TABLE seed_student (username VARCHAR(64) PRIMARY KEY, name VARCHAR(32), student_no VARCHAR(32)) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;")
    lines.append("INSERT INTO seed_student (username, name, student_no) VALUES")
    lines.append(",\n".join(f"  ({sql_value(u)}, {sql_value(n)}, {sql_value(no)})" for u, n, no in STUDENTS) + ";")
    lines.append("INSERT IGNORE INTO user (username, password_hash, role_id, name, status) SELECT s.username, @pwd, (SELECT id FROM role WHERE name='student' LIMIT 1), s.name, 1 FROM seed_student s;")
    lines.append("INSERT IGNORE INTO student_profile (user_id, major_id, student_no, grade) SELECT u.id, 1, s.student_no, '2023' FROM user u JOIN seed_student s ON s.username=u.username;")
    lines.append("")

    lines.append("-- 6. 测试学生修读记录")
    lines.append("DELETE FROM student_record WHERE student_id IN (SELECT id FROM user WHERE username IN ('2323501','2323502','2323503'));")
    lines.append("CREATE TEMPORARY TABLE seed_record (username VARCHAR(64), code VARCHAR(32), score DECIMAL(5,1), semester VARCHAR(16), status TINYINT) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;")
    vals = []
    for username, recs in RECORDS.items():
        for code, score, sem, status in recs:
            vals.append(f"  ({sql_value(username)}, {sql_value(code)}, {sql_value(score)}, {sql_value(sem)}, {status})")
    lines.append("INSERT INTO seed_record (username, code, score, semester, status) VALUES")
    lines.append(",\n".join(vals) + ";")
    lines.append("INSERT INTO student_record (student_id, course_id, score, semester, status, credits) SELECT u.id, c.id, s.score, s.semester, s.status, c.credits FROM seed_record s JOIN user u ON u.username=s.username JOIN course c ON c.code=s.code;")
    lines.append("")
    lines.append("-- 完成")
    lines.append("SELECT 'courses' AS item, COUNT(*) AS cnt FROM course WHERE is_deleted=0;")
    lines.append("SELECT 'students' AS item, COUNT(*) AS cnt FROM student_profile;")
    lines.append("SELECT 'records' AS item, COUNT(*) AS cnt FROM student_record;")
    lines.append("")
    return "\n".join(lines)


def build_plan_doc():
    lines = ["# 2023级计算机科学与技术培养方案", ""]
    lines.append("本方案为计算机系 2023 级计算机科学与技术专业培养方案，总学分 165 学分。")
    lines.append("")
    for cat_id, cat_name in CATEGORIES.items():
        items = [c for c in COURSES if c[4] == cat_id]
        if not items:
            continue
        if cat_id == 2:
            lines.append("## 通识教育课程")
            lines.append("通识教育课程要求 51 学分，其中必修 39 学分、体育选项课 3 学分、综合素质选修课 9 学分。")
            lines.append("")
            lines.append("### 通识教育必修")
            lines.append("通识教育必修要求 39 学分，包含以下课程：")
        elif cat_id == 9:
            lines.append("## 学科基础课程")
            lines.append("学科基础课程要求 43 学分，其中公共基础课 27 学分、专业基础必修 16 学分。")
            lines.append("")
            lines.append("### 公共基础课")
            lines.append("公共基础课要求 27 学分，包含以下课程：")
        elif cat_id == 10:
            lines.append("### 专业基础必修")
            lines.append("专业基础必修要求 16 学分，包含以下课程：")
        elif cat_id == 12:
            lines.append("## 专业课程")
            lines.append("专业课程要求 39 学分，其中专业必修 11 学分、专业选修 28 学分。")
            lines.append("")
            lines.append("### 专业必修")
            lines.append("专业必修要求 11 学分，包含以下课程：")
        elif cat_id == 13:
            lines.append("### 专业选修")
            lines.append("专业选修要求 28 学分，学生应从以下课程中选择：")
        elif cat_id == 15:
            lines.append("## 集中实践环节")
            lines.append("集中实践环节要求 32 学分，其中综合实践 6 学分、专业实践 26 学分。")
            lines.append("")
            lines.append("### 综合实践")
            lines.append("综合实践要求 6 学分，包含以下课程：")
        elif cat_id == 16:
            lines.append("### 专业实践")
            lines.append("专业实践要求 26 学分，包含以下课程：")
        elif cat_id == 3:
            lines.append("### 体育选项课")
            lines.append("体育选项课要求 3 学分，学生应从以下课程中选择：")
        elif cat_id == 5:
            lines.append("### 创新创业类选修课")
            lines.append("创新创业类选修课要求 1 学分，学生应从以下课程中选择：")
        elif cat_id == 6:
            lines.append("### 公共艺术类选修课")
            lines.append("公共艺术类选修课要求 2 学分，学生应从以下课程中选择：")
        elif cat_id == 7:
            lines.append("### 核心素养类选修课")
            lines.append("核心素养类选修课要求 6 学分，学生应从以下课程中选择：")
        lines.append("")
        for code, name, credits, _, _ in items:
            lines.append(f"- {code} {name}：{credits} 学分")
        lines.append("")
    lines.append("## 学分审核规则")
    lines.append("学分审核只统计状态为通过的修读记录。同一门课程有多条通过记录时，按最高成绩对应的记录计入学分，只计算一次。")
    lines.append("父类别学分由子类别汇总，缺口等于要求学分减去已完成学分，缺口小于 0 时按 0 计算。")
    lines.append("")
    return "\n".join(lines)


def build_rules_doc():
    return """# 选课规则说明

## 先修规则

学生选课前必须确认先修课程已通过。数据结构的先修课程是程序设计基础。操作系统的先修课程是数据结构和计算机组成原理。编译原理的先修课程是数据结构和计算机组成原理。先修未通过时，系统不应推荐该课程。

## 重修规则

同一门课程可以多次修读，审核时只取最高成绩。重修成绩低于原成绩时，按原成绩记载。同一门课程多条通过记录不会重复计算学分。

## 选课学期规则

每学期选课学分上限为 30 学分。每学期最多选择 8 门课程。课程时间冲突时，系统应提示冲突，学生需要调整选课。没有开课记录的课程不能推荐。

## 推荐规则

选课推荐优先补足学分缺口大的类别。推荐时排除已通过和正在修读的课程。推荐时排除先修未通过的课程。推荐结果按学分降序、课程代码升序排序。

## 学位授予

学位课平均分要求 70 分以上。毕业论文成绩要求中等以上。
"""


def main():
    MIGRATION.write_text(build_sql(), encoding="utf-8")
    (KNOW / "培养方案.md").write_text(build_plan_doc(), encoding="utf-8")
    (KNOW / "选课规则.md").write_text(build_rules_doc(), encoding="utf-8")
    print("generated:", MIGRATION)
    print("generated:", KNOW / "培养方案.md")
    print("generated:", KNOW / "选课规则.md")
    print("courses:", len(COURSES), "prereqs:", len(PREREQS), "students:", len(STUDENTS))


if __name__ == "__main__":
    main()
