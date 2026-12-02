# Prompt 模板

按设计约定（02 架构 D14），评分与报告 Prompt 以资源文件形式版本化，不在后台提供编辑功能。

建议命名：

- `practice_grading_v1.txt` — 练习简答题批改
- `interview_scoring_v1.txt` — 面试单题评分
- `interview_report_v1.txt` — 面试综合报告

每个模板文件首行注明用途、输入变量与输出 JSON Schema；修改时新增版本号，不覆盖旧版本。
`interview_report.prompt_version` 记录实际使用的版本。
