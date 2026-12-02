// Package excel 负责 Excel 导入解析、模板与导出。
//
// 规划：
//   - .xlsx 使用 github.com/xuri/excelize/v2；
//   - .xls 仅用于导入，使用旧格式读取库（待接入 T12 指定库）；
//   - 导出统一 .xlsx。
//
// 具体实现随题库/课程/面试题库模块落地。
package excel
