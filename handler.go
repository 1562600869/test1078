package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

var validCourses = map[string]bool{"Scratch": true, "Python": true, "机器人": true, "其他": true}

func isValidCourse(c string) bool {
	return validCourses[c]
}

func handleStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListStudents()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Student{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if s.Name == "" || s.ParentPhone == "" || s.Age <= 0 || s.Course == "" {
			writeError(w, 400, "所有字段均为必填")
			return
		}
		if !isValidCourse(s.Course) {
			writeError(w, 400, "课程类型无效，必须是：Scratch、Python、机器人、其他")
			return
		}
		if err := CreateStudent(&s); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, s)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleStudent(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/students/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, 400, "无效ID")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		s.ID = id
		if s.Name == "" || s.ParentPhone == "" || s.Age <= 0 || s.Course == "" {
			writeError(w, 400, "所有字段均为必填")
			return
		}
		if !isValidCourse(s.Course) {
			writeError(w, 400, "课程类型无效，必须是：Scratch、Python、机器人、其他")
			return
		}
		if err := UpdateStudent(&s); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, s)

	case http.MethodDelete:
		if err := DeleteStudent(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已删除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleClasses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListClasses()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Class{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var c Class
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if c.Name == "" || c.CourseType == "" || c.Teacher == "" || c.MaxStudents <= 0 || c.Schedule == "" {
			writeError(w, 400, "所有字段均为必填")
			return
		}
		if err := CreateClass(&c); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, c)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleClass(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/classes/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, 400, "无效ID")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var c Class
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		c.ID = id
		if c.Name == "" || c.CourseType == "" || c.Teacher == "" || c.MaxStudents <= 0 || c.Schedule == "" {
			writeError(w, 400, "所有字段均为必填")
			return
		}
		if err := UpdateClass(&c); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, c)

	case http.MethodDelete:
		if err := DeleteClass(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已删除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleClassStudents(w http.ResponseWriter, r *http.Request) {
	classIDStr := r.URL.Query().Get("class_id")
	studentIDStr := r.URL.Query().Get("student_id")

	switch r.Method {
	case http.MethodGet:
		if classIDStr != "" {
			classID, err := strconv.ParseInt(classIDStr, 10, 64)
			if err != nil {
				writeError(w, 400, "无效class_id")
				return
			}
			list, err := ListClassStudents(classID)
			if err != nil {
				writeError(w, 500, err.Error())
				return
			}
			if list == nil {
				list = []Student{}
			}
			writeJSON(w, 200, list)
			return
		}
		if studentIDStr != "" {
			studentID, err := strconv.ParseInt(studentIDStr, 10, 64)
			if err != nil {
				writeError(w, 400, "无效student_id")
				return
			}
			list, err := ListStudentClasses(studentID)
			if err != nil {
				writeError(w, 500, err.Error())
				return
			}
			if list == nil {
				list = []Class{}
			}
			writeJSON(w, 200, list)
			return
		}
		writeError(w, 400, "需要class_id或student_id参数")

	case http.MethodPost:
		var req struct {
			StudentID int64 `json:"student_id"`
			ClassID   int64 `json:"class_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if req.StudentID <= 0 || req.ClassID <= 0 {
			writeError(w, 400, "student_id和class_id均为必填")
			return
		}
		if err := AddStudentToClass(req.StudentID, req.ClassID); err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint") {
				writeError(w, 409, "该学员已在此班级中")
				return
			}
			writeError(w, 400, err.Error())
			return
		}
		writeJSON(w, 201, map[string]string{"message": "分班成功"})

	case http.MethodDelete:
		var req struct {
			StudentID int64 `json:"student_id"`
			ClassID   int64 `json:"class_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if err := RemoveStudentFromClass(req.StudentID, req.ClassID); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已移除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleCheckins(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		classIDStr := r.URL.Query().Get("class_id")
		date := r.URL.Query().Get("date")
		if classIDStr == "" || date == "" {
			writeError(w, 400, "class_id和date参数均为必填")
			return
		}
		classID, err := strconv.ParseInt(classIDStr, 10, 64)
		if err != nil {
			writeError(w, 400, "无效class_id")
			return
		}
		list, err := ListCheckins(classID, date)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Student{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var req struct {
			ClassID    int64   `json:"class_id"`
			Date       string  `json:"date"`
			StudentIDs []int64 `json:"student_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if req.ClassID <= 0 || req.Date == "" {
			writeError(w, 400, "class_id和date均为必填")
			return
		}
		var added []int64
		var skipped []int64
		for _, sid := range req.StudentIDs {
			inClass, _ := IsStudentInClass(sid, req.ClassID)
			if !inClass {
				skipped = append(skipped, sid)
				continue
			}
			err := CreateCheckin(req.ClassID, req.Date, sid)
			if err != nil {
				if strings.Contains(err.Error(), "UNIQUE constraint") {
					skipped = append(skipped, sid)
					continue
				}
				writeError(w, 500, err.Error())
				return
			}
			added = append(added, sid)
		}
		writeJSON(w, 201, map[string]interface{}{
			"added":    added,
			"skipped":  skipped,
			"message":  fmt.Sprintf("签到完成：成功%d人，跳过%d人", len(added), len(skipped)),
		})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleAttendanceRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	studentIDStr := r.URL.Query().Get("student_id")
	classIDStr := r.URL.Query().Get("class_id")
	if studentIDStr == "" || classIDStr == "" {
		writeError(w, 400, "student_id和class_id参数均为必填")
		return
	}
	studentID, err := strconv.ParseInt(studentIDStr, 10, 64)
	if err != nil {
		writeError(w, 400, "无效student_id")
		return
	}
	classID, err := strconv.ParseInt(classIDStr, 10, 64)
	if err != nil {
		writeError(w, 400, "无效class_id")
		return
	}
	total, err := GetClassTotalSessions(classID)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	checked, err := GetStudentCheckinCount(studentID, classID)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	rate := 0.0
	if total > 0 {
		rate = float64(checked) / float64(total) * 100
	}
	writeJSON(w, 200, map[string]interface{}{
		"student_id":   studentID,
		"class_id":     classID,
		"checkin_count": checked,
		"total_sessions": total,
		"rate":         fmt.Sprintf("%.1f", rate),
	})
}

func handleMonthlyStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		writeError(w, 400, "month参数为必填，格式：YYYY-MM")
		return
	}
	list, err := GetMonthlyStats(month)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if list == nil {
		list = []MonthlyStat{}
	}
	writeJSON(w, 200, list)
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/students", handleStudents)
	mux.HandleFunc("/api/students/", handleStudent)
	mux.HandleFunc("/api/classes", handleClasses)
	mux.HandleFunc("/api/classes/", handleClass)
	mux.HandleFunc("/api/class-students", handleClassStudents)
	mux.HandleFunc("/api/checkins", handleCheckins)
	mux.HandleFunc("/api/attendance-rate", handleAttendanceRate)
	mux.HandleFunc("/api/monthly-stats", handleMonthlyStats)
}
