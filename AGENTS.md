# 开发约束

适用范围：本仓库的所有开发者和 AI agent。遵循用户需求，同时保护现有数据、凭据和未提交的改动。

## 项目结构

开发前先根据此索引定位相关代码，再按需阅读具体实现；本节是导航而非完整文件清单，实际代码为准。项目结构或职责发生变化时，agent 应在同一改动中更新本节，保持路径和说明准确；新增迁移目录或调整迁移方式时，也要同步更新下方数据库变更约束。

- `frontend/`：Svelte 和 Vite 前端。`src/main.js` 为入口，`App.svelte` 管理应用和导航；`Hardware.svelte` 展示硬件基本信息和关联文章；`ReviewArticles.svelte` 实现评测文章列表、详情，以及通过“发布信息”类型标签发布评测或项目；`InfiniteScroll.svelte` 统一实现滚动哨兵分页；`TabList.svelte` 统一实现选项卡样式与键盘交互；`MemberPicker.svelte` 为消息收件人提供分页选择；`ProjectDetailWorkspace.svelte`、`ProjectWorkspace.svelte`、`ProjectApplications.svelte`、`ProjectInvitations.svelte`、`TaskAssignees.svelte`、`TaskPredecessors.svelte`、`TaskChecklist.svelte`、`TaskComments.svelte`、`DeletedTasks.svelte`、`ProjectRequests.svelte`、`ProjectRequestComments.svelte`、`ProjectCollaboration.svelte` 和 `GuestCollaborations.svelte` 实现独立项目工作区、申请审批、邀请接受、任务、负责人、前置关系、清单、评论与回收站、资源请求及其评论、协作设置；`PublicPages.svelte` 展示项目主页、项目大厅和分页参与者头像，并承载独立工作区、申请加入和历史详情路由；`PersonalCenter.svelte`、`SkillEditor.svelte`、`Editors.svelte`、`AdminDirectory.svelte`、`MyProjects.svelte`、`CreateProject.svelte`、`Messages.svelte` 分别实现个人中心、技能编辑、编辑功能、管理控制台的成员/申请/项目目录、我的项目分类、项目发布表单（由发布信息页复用）和站内消息；`CardCanvas.svelte` 负责卡片画布的背景图、元素编辑和展示；`AvatarCrop.svelte` 和 `avatarCrop.js` 负责头像裁切、缩略图生成及裁切计算测试；`ProfileVisibility.svelte`、`VisibilityMemberPicker.svelte` 和 `PasswordSettings.svelte` 分别负责个人主页展示设置、成员选择和密码修改；`VisibilityToggle.svelte` 和 `RedactedText.svelte` 负责名片隐藏设置与等字数涂黑；`Warehouse.svelte` 为已下线的仓库页（保留代码）；`style.css` 为全局样式（含统一的等级/评分档位特效），`tiers.js` 为等级与难度到档位的映射及测试，`i18n*.js` 为多语言及对应测试。
- `backend/`：Go 和 PocketBase 后端。`main.go` 注册应用、路由及备份策略；`invitations.go`、`membership_applications.go`、`roles.go` 处理邀请码、无邀请码入会申请和权限；`hardware_config.go`、`hardware_database.go`、`review_articles.go`、`member_relations.go`、`member_titles.go`、`member_departures.go`、`warehouse*.go`、`public_content.go`、`public_projects.go`、`home.go`、`personal_center.go`、`admin_console.go`、`my_projects.go`、`project_management.go`、`project_workspace.go`、`project_schedule.go`、`project_checklist.go`、`project_task_comments.go`、`project_recycle.go`、`project_collaboration.go`、`project_invitations.go`、`local_test_seed.go`、`messages.go`、`difficulty_voting.go` 分别处理个人硬件配置、硬件数据库与评测文章、成员互动关系、官方头衔、项目成员退出/请离审批、仓库内部逻辑、公共内容、公开项目、首页热门聚合、个人中心聚合、管理控制台目录/审批、我的项目/关注、项目管理和保密协议、项目任务与资源请求、任务字段与顺序、任务清单、任务评论、任务回收站、协作者和项目可见性、项目邀请及接受、本地测试账号与可重复样例、站内消息和难度投票；`card_layout.go` 校验卡片画布布局；`maintenance*.go` 负责维护操作，`*_test.go` 为测试。
- `backend/last_login.go`：记录用户通过密码或 OAuth 成功登录的时间；`backend/migrations/`：版本化 PocketBase 迁移，由后端启动时注册；维护唯一生产部署的升级与恢复路径；`README.md` 记录共创平台表结构，`database-structure.md` 记录当前数据归属、索引和升级恢复约束；`backend/hardware-schema.md` 记录硬件数据库数据模型。
- `scripts/`：隔离本地环境的 Compose 配置、启动、恢复和重置脚本，以及 Windows 开发服务器脚本。
- `dev.ps1`：Windows 前后端开发服务器启动脚本；`Dockerfile`、`compose.yaml`：应用镜像和部署配置；`README.md`：部署、本地测试和备份说明。

## 开发流程

1. 开发前阅读本索引、相关代码和 `README.md`，确认需求、当前分支和工作区状态。不要覆盖或提交他人的未提交改动。
2. 不直接在 `main` 上开发。开发新需求或修复前先获取远端 `main`，确认本地 `main` 是否最新；落后且可安全快进时自动同步，若存在分叉或未提交改动阻碍安全同步则先说明，不覆盖现有工作。创建本地功能或修复分支时检查已有工作和提交关系：通常从最新 `main` 创建独立分支；若已有尚未合并且需要延续的本地工作，则从其最新 commit 顺序创建后续分支，避免从同一旧基点并行分叉造成冲突。不要擅自改写、丢弃或合并他人的工作；遇到无法安全衔接的情况先说明。
3. 线性推进本地开发，及时提交：每完成一个可独立提交的最小改动就创建 commit，不必吝惜 commit。提交应描述实际变更，不要将不相关改动混入同一 commit。
4. 功能完成后运行相关测试并更新必要说明，报告测试结果、限制和未完成事项；不要声称未执行的检查通过。仅当人类明确表示要合并到主分支时，才从功能分支最新 commit 创建面向 `main` 的 PR；确保 PR 包含预期提交。
   **禁止 agent 自主合并 PR 到 `main`。** 需要合并时，先告知人类合并意愿，询问该 PR 是否已充分测试并确认；仅在人类明确确认后才能执行合并。未确认时保持 PR 未合并，不得启用自动合并。获得确认后默认使用 squash merge，除非人类明确要求其他合并方式。
5. 不提交数据库、备份、凭据、`.env`、`node_modules`、构建目录或其他可重新生成的产物。`package-lock.json`、`go.sum` 和项目所需的数据库迁移属于源码依赖或部署记录，应随对应改动提交。
6. 依赖、配置、权限和公开接口变更应有明确用途；优先复用现有实现。不要引入与需求无关的改动。
7. 将相互独立的功能、下线操作和有数据影响的迁移拆分为可独立审查、验证和回退的 PR；确有依赖时说明依赖关系和回退顺序。
8. 一项业务操作涉及多个相互依赖的数据库写入时，使用事务保证全部成功或全部回滚，并验证失败及并发路径。
9. 面向用户或管理员的列表不得静默截断：数据可能超过上限时提供分页或继续加载，并验证跨页访问。查询和聚合应限定在实际需要的数据范围内，避免每次请求扫描全部历史数据。
10. 面向用户或管理员的分页列表使用滚动哨兵自动加载后续页，不要求用户点击“加载更多”等按钮；哨兵应复用 `frontend/src/InfiniteScroll.svelte`，并提供加载、空结果和错误状态。列表 API 必须返回明确的分页状态，避免前端为了填充列表一次取回全部数据。
11. 单选下拉控件统一复用 `frontend/src/Select.svelte` 及其样式；仅在日期、原生多选、复选框等控件语义确实需要时使用原生表单控件。
12. 新增或改造文章、成员、消息、管理目录等可增长列表时，必须使用有界分页接口和 `InfiniteScroll.svelte` 滚动哨兵；不要仅在主要列表分页后仍在下拉选项或筛选面板中一次加载全量记录。
13. 所有面向用户的界面文案都必须接入现有 i18n（Svelte 模板用 `$t('简体中文原文')`，脚本用 `get(t)(...)`），包括导航、按钮、标题、表单标签、占位符、无障碍名称、空状态、错误和通知。新增或改写文案时，必须在对应 `i18n-*.js` 词典中补齐繁体中文、日文和英文，并验证四种语言显示；不要把中文或英文直接硬编码在界面中作为翻译缺失时的后备文本。用户撰写的内容和专有名称保持原样。

## Linux：测试与部署

- Linux 开发和测试只使用 Docker；安装 Docker、Docker Compose 2.24.4 或更新版本，不在宿主机启动开发服务器或运行测试。
- 在仓库根目录运行 `sh scripts/local-up.sh` 构建并启动隔离的本地测试环境，默认访问 `http://localhost:18764`。每次启动时，`backend/local_test_seed.go` 确保普通测试会员 `test` / `test123` 和电子产品项目样例可用。新建测试数据库的管理员账号为 `admin`，密码为 `admin123`；已有数据库不会重置管理员。
- 需要时运行 `sh scripts/local-restore.sh /path/backup.zip` 导入备份；确认后运行 `sh scripts/local-reset.sh` 清除本地测试数据。恢复和清除前确认目标和数据影响。
- 根据改动在隔离容器中运行适当检查，例如 `go test ./...` 和 `npm ci && npm run build`。Go 测试覆盖备份验证与仓库文件安全。界面改动还要在浏览器检查实际页面。
- 生产部署仅使用经过合并和验证的 `main`：在部署环境检出目标 `main` 版本后，按照 `README.md` 执行 `docker compose up -d --build`。先备份并确认恢复方案；不使用本地测试脚本部署生产。

## Windows：测试与部署

- 优先使用 Docker Desktop 和 WSL 2，在 WSL 的 Linux shell 中执行上述 Linux 测试命令。确保 Docker Desktop 的 WSL 集成可用；不要假设 PowerShell 能直接执行 `.sh` 脚本。
- 无法使用 WSL 和 Docker 时，才在 Windows PowerShell 中使用 `scripts/dev-backend.ps1` 和 `scripts/dev-frontend.ps1` 启动开发服务器；准备步骤和隔离数据目录见 `README.md`。
- 启动开发服务器时，如果端口被占用，先检查占用进程；若为上一次未正确关闭的开发服务器，先停止该服务器及其子进程，再重新启动。不要终止不属于本项目的进程，也不要改用其他端口掩盖冲突。
- 在 Windows 上准备生产部署时，同样使用 Docker Compose，从已合并并验证的 `main` 部署，执行 `docker compose up -d --build`。生产配置、数据卷和凭据与本地测试环境分离。

## PocketBase 数据库变更

- 数据库结构或数据变更必须有版本化、可重复执行的迁移，并随功能提交。不要手动修改生产数据库来代替迁移。
- 项目只有一个跟随 `main` 的生产部署。以该部署实际版本为升级起点，不为不存在的旧部署或已执行完毕的历史迁移增加兼容代码；不假设本地分支或 `main` 已部署，无法确认生产版本时说明不确定性。
- 保留生产数据和所需备份的恢复能力。迁移应兼容当前生产数据库；恢复旧备份时，先确认备份对应的版本及迁移历史，可使用对应版本恢复或另行制定迁移方案，不要求所有历史备份直接升级到最新版本。不要修改生产数据库或迁移记录来绕过迁移。
- 不直接修改或删除已应用的迁移；确需建立新基线时，先确认生产迁移记录、所需备份及回滚方式，再验证当前生产版本升级、空数据库初始化和约定的备份恢复路径。迁移数量本身不要求强制合并；无法安全整理时保留历史并说明原因。
- 重命名、重构或扩展功能时保留当前用户数据，不得通过清空数据简化升级。确需删除数据时，先明确受影响数据、备份与恢复方法并取得用户确认。
- 数据库变更应在隔离环境验证相关升级与恢复路径；涉及不可逆操作或可能丢失数据时，先说明影响并取得用户确认。

## 环境与数据安全

- **绝不在生产环境进行开发或测试。生产环境只能部署来自 `main` 的版本。** 不要在生产环境运行测试脚本、测试账号初始化或破坏性验证。
- 本地测试使用独立 Compose 项目和数据卷；不要对其他项目执行全局清理。删除数据、恢复备份、覆盖文件或执行其他不可逆操作前，明确目标、影响和恢复方法，并取得用户确认。
- 生产备份可能包含个人信息、账户和外部服务凭据。仅在获授权的隔离测试环境中使用，不提交、不公开、不粘贴敏感数据；测试后按要求安全清理。
- 对认证、授权、备份和数据库变更验证正常路径及关键失败路径。保持管理员权限、邀请码限制和数据恢复能力，不为测试削弱生产安全设置。
- 部署前确认版本、环境、备份和回滚方式；部署后检查服务状态。生产部署或其他外部有影响的操作须由用户明确授权。
