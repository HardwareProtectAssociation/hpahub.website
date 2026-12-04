package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

const localTestProjectID = "localtestproj01"

type localChecklistSeed struct {
	ID, Title string
	Done      bool
}

type localTaskSeed struct {
	ID, Title, Description, Status, BorderColor string
	StartOffset, EndOffset, CompletedOffset     int
	Predecessors, Assignees                     []string
	Checklist                                   []localChecklistSeed
	Comment                                     string
}

type localRequestSeed struct {
	ID, Title, Description, Status, Reason, Comment string
	CloseOffset                                     int
}

type localTestUserSeed struct {
	id, email, name, gender, personality, currentStatus, identity string
	age, avatar                                                   int
}

var localTestTasks = []localTaskSeed{
	{ID: "localtask000001", Title: "需求确认：USB 温湿度记录仪", Description: "确定 USB 供电、温湿度采样、离线记录、桌面查看和首批打样目标。", Status: "completed", StartOffset: -24, EndOffset: -22, CompletedOffset: -22, Assignees: []string{localTestUserID, "localtestpcb001"}, Comment: "需求基线已与首批试用者确认。"},
	{ID: "localtask000002", Title: "系统框图与电源预算", Description: "拆分传感器、MCU、USB-C、电源保护、存储和桌面通信模块。", Status: "completed", StartOffset: -21, EndOffset: -18, CompletedOffset: -18, Predecessors: []string{"localtask000001"}, Assignees: []string{localTestUserID, "localtestpcb001"}},
	{ID: "localtask000003", Title: "原理图设计与评审", Description: "完成 MCU、传感器、USB 保护和调试接口原理图，并检查关键器件选型。", Status: "completed", StartOffset: -17, EndOffset: -10, CompletedOffset: -10, Predecessors: []string{"localtask000002"}, Assignees: []string{"localtestpcb001", localTestUserID}, Checklist: []localChecklistSeed{{"lcheck03a000001", "电源与 USB-C 保护复核", true}, {"lcheck03b000001", "传感器与调试接口检查", true}}, Comment: "原理图评审通过，进入 PCB layout。"},
	{ID: "localtask000004", Title: "温湿度传感器精度验证", Description: "对比参考仪表，记录温度偏差、湿度偏差和稳定时间。", Status: "completed", StartOffset: -15, EndOffset: -7, CompletedOffset: -7, Predecessors: []string{"localtask000002"}, Assignees: []string{"localtestpcb001", "localtestmfg001"}},
	{ID: "localtask000005", Title: "USB-C 与保护电路 PCB layout", Description: "完成两层板摆件布线、差分线和 ESD 保护布局；当前比原计划晚两天，打样任务会顺延到今天。", Status: "in_progress", BorderColor: "orange", StartOffset: -6, EndOffset: -2, Predecessors: []string{"localtask000003"}, Assignees: []string{"localtestpcb001", "localtestfw0001"}, Checklist: []localChecklistSeed{{"lcheck05a000001", "确认 USB-C 连接器封装", true}, {"lcheck05b000001", "复核 USB 差分线与回流路径", false}, {"lcheck05c000001", "完成 DRC 并检查 ESD 器件间距", false}}, Comment: "USB 保护器件已调整位置，今天完成 DRC 后提交 Gerber。"},
	{ID: "localtask000006", Title: "PCB 快速打样与 SMT", Description: "制作 5 套样板，完成贴片、焊接检查和首轮上电。", Status: "open", StartOffset: -1, EndOffset: 7, Predecessors: []string{"localtask000005"}, Assignees: []string{"localtestpcb001", "localtestmfg001"}, Comment: "样板厂需要 Gerber、坐标文件和 BOM。"},
	{ID: "localtask000007", Title: "固件：采样、校准与本地存储", Description: "实现定时采样、校准参数、掉电保护和 CSV 导出协议。", Status: "in_progress", StartOffset: -10, EndOffset: 2, Predecessors: []string{"localtask000003"}, Assignees: []string{"localtestfw0001", localTestUserID}, Checklist: []localChecklistSeed{{"lcheck07a000001", "传感器 I²C 采样", true}, {"lcheck07b000001", "校准参数持久化", false}, {"lcheck07c000001", "掉电恢复与 CSV 日志", false}}, Comment: "基础采样已跑通，正在补掉电恢复测试。"},
	{ID: "localtask000008", Title: "桌面软件：实时曲线与数据导出", Description: "实现设备连接、实时曲线、历史数据浏览和 CSV 导出。", Status: "in_progress", StartOffset: -10, EndOffset: 2, Predecessors: []string{"localtask000003"}, Assignees: []string{"localtestfw0001", localTestUserID}},
	{ID: "localtask000009", Title: "固件与桌面软件联调", Description: "联调设备发现、采样数据帧、断线重连和长时间记录。", Status: "open", StartOffset: 1, EndOffset: 5, Predecessors: []string{"localtask000007", "localtask000008"}, Assignees: []string{localTestUserID, "localtestfw0001"}},
	{ID: "localtask000010", Title: "整机装配与外壳迭代", Description: "装配 PCB、USB 线和外壳，检查接口强度、传感器开孔与装配公差。", Status: "open", StartOffset: 6, EndOffset: 8, Predecessors: []string{"localtask000006", "localtask000009"}, Assignees: []string{"localtestmfg001", "localtestpcb001"}},
	{ID: "localtask000011", Title: "稳定性、精度与 USB 兼容性测试", Description: "覆盖 72 小时连续记录、温湿度精度、不同电脑端口和异常断连。", Status: "open", StartOffset: 8, EndOffset: 10, Predecessors: []string{"localtask000010"}, Assignees: []string{localTestUserID, "localtestfw0001", "localtestmfg001"}},
	{ID: "localtask000012", Title: "发布包、装配文档与首批交付", Description: "整理固件与桌面软件发布包、装配说明、测试记录和首批试用反馈。", Status: "open", StartOffset: 10, EndOffset: 12, Predecessors: []string{"localtask000011"}, Assignees: []string{localTestUserID, "localtestmfg001"}},
}

var localTestRequests = []localRequestSeed{
	{ID: "lrequest0000001", Title: "申请首批 PCB 快速打样", Description: "需要 5 套两层板快速打样并贴片，提供 Gerber、BOM 和坐标文件；希望本周确认工艺与交期。", Status: "open", Comment: "样板厂已收到资料，正在确认 USB-C 连接器库存和贴片档期。"},
	{ID: "lrequest0000002", Title: "外壳 3D 打印样件", Description: "需要 3 个外壳样件，重点确认 USB-C 开口、传感器通风孔和桌面摆放稳定性。", Status: "closed", Reason: "resolved", CloseOffset: -2, Comment: "首轮样件已收到，开孔尺寸确认完成。"},
}

func ensureLocalTestSeed(app core.App) error {
	if os.Getenv("HPA_LOCAL_TEST") != "1" {
		return nil
	}
	if err := ensureLocalTestAccount(app); err != nil {
		return err
	}
	if err := ensureLocalTestHardware(app); err != nil {
		return err
	}
	return app.RunInTransaction(seedLocalTestProject)
}

func seedLocalTestProject(tx core.App) error {
	users := []localTestUserSeed{
		{id: localTestUserID, email: "test@hpahub.local", name: "测试负责人", gender: "male", personality: "INTJ", currentStatus: "free", age: 29, identity: "项目策划者", avatar: 0},
		{id: "localtestpcb001", email: "test-pcb@hpahub.local", name: "林工 · PCB", gender: "female", personality: "ISTP", currentStatus: "busy", age: 31, identity: "电子工程师", avatar: 1},
		{id: "localtestfw0001", email: "test-firmware@hpahub.local", name: "周工 · 固件", gender: "nonbinary", personality: "INTP", currentStatus: "free", age: 27, identity: "嵌入式开发者", avatar: 2},
		{id: "localtestmfg001", email: "test-fab@hpahub.local", name: "陈工 · 打样", gender: "female", personality: "ESTJ", currentStatus: "busy", age: 34, identity: "数字制造者", avatar: 3},
	}
	for index, user := range users {
		if err := ensureLocalSeedUser(tx, user); err != nil {
			return err
		}
		if err := seedLocalUserIdentity(tx, user, index); err != nil {
			return err
		}
	}
	project, isNew, err := localSeedRecord(tx, "projects", localTestProjectID)
	if err != nil {
		return err
	}
	if !isNew && project.GetString("owner_user_id") != localTestUserID {
		return errors.New("local test project ID is already in use")
	}
	project.Set("creator_user_id", localTestUserID)
	project.Set("owner_user_id", localTestUserID)
	project.Set("title", "USB 温湿度记录仪")
	project.Set("summary", "从需求、原理图和 PCB layout，到固件、桌面软件、联调、测试与首批发布的完整小团队样例。")
	project.Set("description", map[string]any{"text": "制作一款可连接电脑的 USB 温湿度记录仪，支持本地存储、实时曲线和 CSV 导出。样例包含并行开发、多前置汇合、逾期 PCB layout、外部打样请求和多成员协作。"})
	project.Set("review_status", "approved")
	project.Set("execution_status", "ongoing")
	project.Set("collaboration_mode", "collaborative")
	project.Set("join_mode", "open")
	project.Set("adventure_style", "project")
	project.Set("version", 1)
	project.Set("is_private", false)
	project.Set("board_status_order", []string{"open", "in_progress", "submitted", "completed", "cancelled"})
	project.Set("planned_start_date", localSeedDate(-24))
	project.Set("published_at", time.Now())
	if isNew {
		if err := saveNewIdentifiedRecord(tx, project); err != nil {
			return err
		}
	} else if err := tx.Save(project); err != nil {
		return err
	}

	if err := seedLocalProjectMembers(tx, project); err != nil {
		return err
	}
	if err := seedLocalProjectTasks(tx, project); err != nil {
		return err
	}
	if err := seedLocalProjectRequests(tx, project); err != nil {
		return err
	}
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return err
	}
	today, err := time.Parse("2006-01-02", time.Now().In(location).Format("2006-01-02"))
	if err != nil {
		return err
	}
	return updateProjectSchedule(tx, project.Id, "localtask000001", today)
}

func ensureLocalSeedUser(tx core.App, seed localTestUserSeed) error {
	user, isNew, err := localSeedRecord(tx, "users", seed.id)
	if err != nil {
		return err
	}
	if !isNew && (user.Email() != seed.email || user.GetString("registration_source") != "seed") {
		return errors.New("local test user ID is already in use: " + seed.id)
	}
	if isNew {
		user.SetEmail(seed.email)
		user.Set("role", "member")
		user.Set("account_status", "active")
		user.Set("registration_source", "seed")
		user.SetPassword("test123")
		user.GetRaw(core.FieldNamePassword).(*core.PasswordFieldValue).Plain = ""
		user.RefreshTokenKey()
	}
	user.Set("role", "member")
	user.Set("account_status", "active")
	user.Set("profilePublic", true)
	user.Set("name", seed.name)
	user.Set("display_name", seed.name)
	user.Set("gender", seed.gender)
	user.Set("personality", seed.personality)
	user.Set("current_status", seed.currentStatus)
	user.Set("age", seed.age)
	if user.GetString("avatar") == "" {
		avatar, err := localTestAvatar(seed.avatar)
		if err != nil {
			return err
		}
		file, err := filesystem.NewFileFromBytes(avatar, fmt.Sprintf("local-test-avatar-%d.png", seed.avatar+1))
		if err != nil {
			return err
		}
		user.Set("avatar", file)
	}
	if isNew {
		if err := saveNewIdentifiedRecord(tx, user); err != nil {
			return err
		}
		user.Set("name", seed.name)
		user.Set("display_name", seed.name)
		return tx.Save(user)
	}
	return tx.Save(user)
}

func seedLocalUserIdentity(tx core.App, seed localTestUserSeed, index int) error {
	identity, err := tx.FindFirstRecordByFilter("collaboration_identities", "name = {:name} && enabled = true", dbx.Params{"name": seed.identity})
	if err != nil {
		return err
	}
	relationID := fmt.Sprintf("localident%05d", index+1)
	relation, isNew, err := localSeedRecord(tx, "user_identities", relationID)
	if err != nil {
		return err
	}
	if !isNew && (relation.GetString("user_id") != seed.id || relation.GetString("identity_id") != identity.Id) {
		return errors.New("local test identity ID is already in use")
	}
	relation.Set("user_id", seed.id)
	relation.Set("identity_id", identity.Id)
	relation.Set("featured", true)
	return tx.Save(relation)
}

func localTestAvatar(index int) ([]byte, error) {
	type palette struct {
		background, halo, hair, skin, shirt, feature color.RGBA
		longHair, fringe                             bool
	}
	colors := []palette{
		{background: color.RGBA{R: 245, G: 235, B: 214, A: 255}, halo: color.RGBA{R: 225, G: 202, B: 162, A: 255}, hair: color.RGBA{R: 58, G: 43, B: 39, A: 255}, skin: color.RGBA{R: 231, G: 177, B: 137, A: 255}, shirt: color.RGBA{R: 54, G: 125, B: 105, A: 255}, feature: color.RGBA{R: 76, G: 48, B: 43, A: 255}, fringe: true},
		{background: color.RGBA{R: 222, G: 237, B: 239, A: 255}, halo: color.RGBA{R: 184, G: 216, B: 221, A: 255}, hair: color.RGBA{R: 45, G: 58, B: 78, A: 255}, skin: color.RGBA{R: 244, G: 204, B: 173, A: 255}, shirt: color.RGBA{R: 202, G: 119, B: 77, A: 255}, feature: color.RGBA{R: 62, G: 47, B: 47, A: 255}, longHair: true, fringe: true},
		{background: color.RGBA{R: 236, G: 226, B: 242, A: 255}, halo: color.RGBA{R: 208, G: 190, B: 225, A: 255}, hair: color.RGBA{R: 59, G: 72, B: 59, A: 255}, skin: color.RGBA{R: 196, G: 139, B: 111, A: 255}, shirt: color.RGBA{R: 111, G: 91, B: 157, A: 255}, feature: color.RGBA{R: 56, G: 43, B: 45, A: 255}, longHair: true},
		{background: color.RGBA{R: 224, G: 239, B: 223, A: 255}, halo: color.RGBA{R: 191, G: 221, B: 181, A: 255}, hair: color.RGBA{R: 90, G: 57, B: 42, A: 255}, skin: color.RGBA{R: 220, G: 166, B: 128, A: 255}, shirt: color.RGBA{R: 183, G: 92, B: 105, A: 255}, feature: color.RGBA{R: 71, G: 43, B: 40, A: 255}, longHair: true, fringe: true},
	}
	style := colors[index%len(colors)]
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: style.background}, image.Point{}, draw.Src)
	localAvatarOval(img, image.Rect(7, 7, 89, 89), style.halo)
	localAvatarOval(img, image.Rect(11, 62, 85, 116), style.shirt)
	draw.Draw(img, image.Rect(40, 54, 56, 76), &image.Uniform{C: style.skin}, image.Point{}, draw.Src)
	localAvatarOval(img, image.Rect(22, 10, 74, 71), style.hair)
	if style.longHair {
		localAvatarOval(img, image.Rect(21, 30, 37, 78), style.hair)
		localAvatarOval(img, image.Rect(59, 30, 75, 78), style.hair)
	}
	localAvatarOval(img, image.Rect(29, 22, 67, 65), style.skin)
	if style.fringe {
		localAvatarOval(img, image.Rect(27, 15, 69, 40), style.hair)
	}
	localAvatarOval(img, image.Rect(36, 42, 42, 48), style.feature)
	localAvatarOval(img, image.Rect(54, 42, 60, 48), style.feature)
	localAvatarOval(img, image.Rect(44, 54, 52, 58), style.feature)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}

func localAvatarOval(img *image.RGBA, bounds image.Rectangle, fill color.RGBA) {
	cx, cy := float64(bounds.Min.X+bounds.Max.X)/2, float64(bounds.Min.Y+bounds.Max.Y)/2
	rx, ry := float64(bounds.Dx())/2, float64(bounds.Dy())/2
	visible := bounds.Intersect(img.Bounds())
	for y := visible.Min.Y; y < visible.Max.Y; y++ {
		for x := visible.Min.X; x < visible.Max.X; x++ {
			dx, dy := (float64(x)+.5-cx)/rx, (float64(y)+.5-cy)/ry
			if dx*dx+dy*dy <= 1 {
				img.SetRGBA(x, y, fill)
			}
		}
	}
}

func seedLocalProjectMembers(tx core.App, project *core.Record) error {
	for index, member := range []struct{ id, duties, permission string }{
		{"localtestpcb001", "原理图、PCB layout 与 DRC", "write"},
		{"localtestfw0001", "采样固件、校准与桌面软件", "write"},
		{"localtestmfg001", "PCB 打样、贴片与外壳装配", "read"},
	} {
		membershipID := []string{"localmember0001", "localmember0002", "localmember0003"}[index]
		membership, isNew, err := localSeedRecord(tx, "project_members", membershipID)
		if err != nil {
			return err
		}
		if !isNew && (membership.GetString("project_id") != project.Id || membership.GetString("user_id") != member.id) {
			return errors.New("local test membership ID is already in use")
		}
		membership.Set("project_id", project.Id)
		membership.Set("user_id", member.id)
		membership.Set("duties", member.duties)
		membership.Set("status", "active")
		membership.Set("joined_at", time.Now())
		membership.Set("is_core_member", index < 2)
		if err := tx.Save(membership); err != nil {
			return err
		}
		grantID := []string{"localgrant00001", "localgrant00002", "localgrant00003"}[index]
		grant, isNew, err := localSeedRecord(tx, "project_permission_grants", grantID)
		if err != nil {
			return err
		}
		if !isNew && (grant.GetString("project_id") != project.Id || grant.GetString("user_id") != member.id) {
			return errors.New("local test permission ID is already in use")
		}
		grant.Set("project_id", project.Id)
		grant.Set("user_id", member.id)
		grant.Set("permission_code", member.permission)
		grant.Set("granted_by", localTestUserID)
		grant.Set("granted_at", time.Now())
		grant.Set("revoked_at", "")
		if err := tx.Save(grant); err != nil {
			return err
		}
	}
	return nil
}

func seedLocalProjectTasks(tx core.App, project *core.Record) error {
	boardPositions := map[string]int{}
	for index, seed := range localTestTasks {
		task, isNew, err := localSeedRecord(tx, "project_tasks", seed.ID)
		if err != nil {
			return err
		}
		if !isNew && task.GetString("project_id") != project.Id {
			return errors.New("local test task ID is already in use")
		}
		task.Set("project_id", project.Id)
		task.Set("creator_user_id", localTestUserID)
		task.Set("title", seed.Title)
		task.Set("description", seed.Description)
		task.Set("status", seed.Status)
		task.Set("planned_start", localSeedDate(seed.StartOffset))
		task.Set("planned_end", localSeedDate(seed.EndOffset))
		task.Set("completed_at", "")
		if seed.Status == "completed" {
			task.Set("completed_at", localSeedDate(seed.CompletedOffset))
		}
		task.Set("revision", 1)
		task.Set("deleted_at", "")
		task.Set("border_color", seed.BorderColor)
		task.Set("board_position", boardPositions[seed.Status])
		boardPositions[seed.Status]++
		task.Set("gantt_position", index)
		if err := tx.Save(task); err != nil {
			return err
		}
		if err := seedLocalTaskAssignees(tx, task, seed.Assignees); err != nil {
			return err
		}
		for _, checklist := range seed.Checklist {
			item, isNew, err := localSeedRecord(tx, "project_task_checklist", checklist.ID)
			if err != nil {
				return err
			}
			if !isNew && item.GetString("task_id") != task.Id {
				return errors.New("local test checklist ID is already in use")
			}
			item.Set("task_id", task.Id)
			item.Set("title", checklist.Title)
			item.Set("done", checklist.Done)
			if err := tx.Save(item); err != nil {
				return err
			}
		}
		if seed.Comment != "" {
			commentID := "lcomment00000" + seed.ID[len(seed.ID)-2:]
			comment, isNew, err := localSeedRecord(tx, "project_task_comments", commentID)
			if err != nil {
				return err
			}
			if !isNew && comment.GetString("task_id") != task.Id {
				return errors.New("local test comment ID is already in use")
			}
			comment.Set("task_id", task.Id)
			comment.Set("author_id", seed.Assignees[0])
			comment.Set("body", seed.Comment)
			if err := tx.Save(comment); err != nil {
				return err
			}
		}
	}
	dependencies := []struct{ id, task, predecessor string }{
		{"ldep00000000001", "localtask000002", "localtask000001"},
		{"ldep00000000002", "localtask000003", "localtask000002"},
		{"ldep00000000003", "localtask000004", "localtask000002"},
		{"ldep00000000004", "localtask000005", "localtask000003"},
		{"ldep00000000005", "localtask000006", "localtask000005"},
		{"ldep00000000006", "localtask000007", "localtask000003"},
		{"ldep00000000007", "localtask000008", "localtask000003"},
		{"ldep00000000008", "localtask000009", "localtask000007"},
		{"ldep00000000009", "localtask000009", "localtask000008"},
		{"ldep00000000010", "localtask000010", "localtask000006"},
		{"ldep00000000011", "localtask000010", "localtask000009"},
		{"ldep00000000012", "localtask000011", "localtask000010"},
		{"ldep00000000013", "localtask000012", "localtask000011"},
	}
	for _, dependency := range dependencies {
		row, isNew, err := localSeedRecord(tx, "project_task_dependencies", dependency.id)
		if err != nil {
			return err
		}
		if !isNew && (row.GetString("task_id") != dependency.task || row.GetString("predecessor_id") != dependency.predecessor) {
			return errors.New("local test dependency ID is already in use")
		}
		row.Set("task_id", dependency.task)
		row.Set("predecessor_id", dependency.predecessor)
		if err := tx.Save(row); err != nil {
			return err
		}
	}
	return nil
}

func seedLocalTaskAssignees(tx core.App, task *core.Record, userIDs []string) error {
	for index, userID := range userIDs {
		id := fmt.Sprintf("lasg%s%05d", task.Id[len(task.Id)-6:], index+1)
		assignment, isNew, err := localSeedRecord(tx, "project_task_assignees", id)
		if err != nil {
			return err
		}
		if !isNew && (assignment.GetString("task_id") != task.Id || assignment.GetString("user_id") != userID) {
			return errors.New("local test assignee ID is already in use")
		}
		assignment.Set("task_id", task.Id)
		assignment.Set("user_id", userID)
		if err := tx.Save(assignment); err != nil {
			return err
		}
	}
	return nil
}

func seedLocalProjectRequests(tx core.App, project *core.Record) error {
	for index, seed := range localTestRequests {
		request, isNew, err := localSeedRecord(tx, "project_resource_requests", seed.ID)
		if err != nil {
			return err
		}
		if !isNew && (request.GetString("project_id") != project.Id || request.GetString("creator_user_id") != localTestUserID) {
			return errors.New("local test request ID is already in use")
		}
		request.Set("project_id", project.Id)
		request.Set("creator_user_id", localTestUserID)
		request.Set("title", seed.Title)
		request.Set("description", seed.Description)
		request.Set("status", seed.Status)
		request.Set("close_reason", seed.Reason)
		request.Set("closed_by", "")
		request.Set("closed_at", "")
		if seed.Status == "closed" {
			request.Set("closed_by", localTestUserID)
			request.Set("closed_at", localSeedDate(seed.CloseOffset))
		}
		if err := tx.Save(request); err != nil {
			return err
		}
		commentID := []string{"lrcomment000001", "lrcomment000002"}[index]
		comment, isNew, err := localSeedRecord(tx, "project_request_comments", commentID)
		if err != nil {
			return err
		}
		if !isNew && (comment.GetString("request_id") != request.Id) {
			return errors.New("local test request comment ID is already in use")
		}
		comment.Set("request_id", request.Id)
		comment.Set("author_id", []string{"localtestmfg001", "localtestpcb001"}[index])
		comment.Set("body", seed.Comment)
		if err := tx.Save(comment); err != nil {
			return err
		}
	}
	return nil
}

func localSeedRecord(app core.App, collectionName, id string) (*core.Record, bool, error) {
	record, err := app.FindRecordById(collectionName, id)
	if err == nil {
		return record, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}
	collection, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return nil, false, err
	}
	record = core.NewRecord(collection)
	record.Id = id
	return record, true, nil
}

func localSeedDate(offset int) string {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		location = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	return time.Now().In(location).AddDate(0, 0, offset).Format("2006-01-02")
}
