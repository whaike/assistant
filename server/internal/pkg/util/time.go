package util

import (
	"time"

	"github.com/whaike/life-assistant/internal/model"
)

// GetCurrentTime 获取当前UTC时间
func GetCurrentTime() time.Time {
	return time.Now().UTC()
}

// FormatTime 格式化时间
func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// ParseTime 解析时间字符串
func ParseTime(timeStr string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", timeStr)
}

// GetStartOfDay 获取某天的开始时间
func GetStartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// GetEndOfDay 获取某天的结束时间
func GetEndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// GetStartOfMonth 获取某月的开始时间
func GetStartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// GetEndOfMonth 获取某月的结束时间
func GetEndOfMonth(t time.Time) time.Time {
	return GetStartOfMonth(t).AddDate(0, 1, 0).Add(-time.Nanosecond)
}

// GetStartOfYear 获取某年的开始时间
func GetStartOfYear(t time.Time) time.Time {
	return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
}

// GetEndOfYear 获取某年的结束时间
func GetEndOfYear(t time.Time) time.Time {
	return time.Date(t.Year(), 12, 31, 23, 59, 59, 999999999, t.Location())
}

// CalculatePeriodDates 根据周期类型和基准日期计算开始和结束日期
func CalculatePeriodDates(periodType model.PeriodType, baseDate time.Time) (start, end time.Time) {
	year, month, _ := baseDate.Date()
	location := baseDate.Location()

	switch periodType {
	case model.PeriodMonth:
		// 月度：当月1号 00:00:00 ~ 当月最后一天 23:59:59
		start = time.Date(year, month, 1, 0, 0, 0, 0, location)
		end = GetEndOfMonth(baseDate)

	case model.PeriodHalfYear:
		// 半年度：1-6月 或 7-12月
		if month <= 6 {
			// 上半年：1月1日 ~ 6月30日
			start = time.Date(year, 1, 1, 0, 0, 0, 0, location)
			end = time.Date(year, 6, 30, 23, 59, 59, 999999999, location)
		} else {
			// 下半年：7月1日 ~ 12月31日
			start = time.Date(year, 7, 1, 0, 0, 0, 0, location)
			end = time.Date(year, 12, 31, 23, 59, 59, 999999999, location)
		}

	case model.PeriodYear:
		// 年度：1月1日 ~ 12月31日
		start = GetStartOfYear(baseDate)
		end = GetEndOfYear(baseDate)

	default:
		// 默认返回当天
		start = GetStartOfDay(baseDate)
		end = GetEndOfDay(baseDate)
	}

	return start, end
}

// GetCurrentPeriodDates 获取当前周期的日期范围
func GetCurrentPeriodDates(periodType model.PeriodType) (start, end time.Time) {
	return CalculatePeriodDates(periodType, time.Now())
}

// IsPeriodExpired 判断周期是否已过期
func IsPeriodExpired(endDate time.Time) bool {
	return time.Now().After(endDate)
}

// GetDaysRemaining 计算剩余天数
func GetDaysRemaining(endDate time.Time) int {
	duration := endDate.Sub(time.Now())
	days := int(duration.Hours() / 24)
	if days < 0 {
		return 0
	}
	return days
}
