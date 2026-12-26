# ugitgo 首次 GitHub 发布与 macOS 公证检查

本清单补充 `docs/verification.md` 和 `docs/ugitgo-parity-CN.md`。目标是从同一 Git 提交交付可独立运行、经 Apple 公证的 macOS 应用和磁盘映像，并保留原有跨平台验证。只把已核验的提交、版本、架构和附件写入发布说明。

## 一、版本及更新来源

1. 核对当前 fork 的所有者、默认分支、候选提交、版本和远端标签。只向当前授权的 fork 发布。版本必须在包元数据、关于窗口、发布说明和 Git 标签中一致。已有标签不得覆盖。
2. 检查 `mygo.json` 的应用标识、slug、更新仓库和验证公钥，`internal/app/releases.go` 及 `releases_package.go` 的页面及 API 地址。逐一检查安装路径、命令行入口、单实例锁和数据目录。共存测试必须证明启动 ugitgo 不会转交给正在运行的上游应用，旧配置、仓库和未保存内容不受影响。明确需要兼容的旧数据须有备份和回滚方案。
3. 检查 `.github/workflows/release.yml` 的标签触发规则。当前改造后的工作流只调用 Verify。发布前确认所有上传目标均为 fork，草稿只有在最终公证件验证后才能公开。不能把本地公证件与 CI 生成的另一份未经公证的包混用。
4. MyGo 上传需要独立的更新签名配置，Apple Developer ID 不能替代它。确认更新签名私钥可通过安全入口使用，公钥属于本产品。禁止沿用上游的发布目标或通过关闭验证规避失败。凭据只保存在系统钥匙串或授权的密钥管理服务中。

## 二、回归矩阵

| 触发条件 | 预期结果与自动化入口 | 还需在原生应用中核实 |
| --- | --- | --- |
| 新装、升级、恢复标签、显式启动项 | 运行 TestParityWorkspace 系列和设置兼容测试。检查缺少配置字段、未知值和旧数据恢复 | 普通新仓库默认工作区，指定编辑器或恢复会话不丢失，旧版可并行运行 |
| 首页路径入口更改 | 通过真实控件进入路径页并回车，检查新建、收藏、远程、失败重试。执行 Home、Recent、Picker 及依赖 openFixture 的测试 | 中文快捷键、焦点、双击和小窗口命中范围 |
| 暂存区已有内容、部分暂存、钩子或并发更新 | TestParitySelectedCommit、TestParityWorkingTreeDiff、TestParityIndependentPending。验证原索引与无关路径不变，钩子拒绝和 HEAD 再推进时不丢数据 | 用隔离 Git 仓库核对双击、批量、选中提交、取消、撤销及冲突中止 |
| 工作区与编辑器切换，异步加载和过期结果 | TestParityWorkspaceBreadcrumbDoubleClickAndBackToEditor、TestParityWorkspaceAsyncDropsStaleSessionGenerationPath、历史预览切换测试 | 切换目录和仓库后旧内容不回流，重新打开文件保留未保存编辑 |
| 窗口变宽、变窄、拖动分隔条 | MyGo vet，TestChangesFileTreeFoldsDirectoriesAndRestoresFlatPaths、TestParityShell、TestParityProfessionalChanges 和 TestParityHistory | 初始工作区、历史和变更按实测尺寸对照，手调宽度不被重置，Ctrl+H 与点击一致 |
| 高级功能、中断与恢复 | 保留 SSH、容器、工作树、jj、恢复日记、补丁及推送确认测试。执行验证工作流的 OpenSSH、并发、jj 及各平台冒烟检查 | 只用受控测试数据验证断连、取消重试、权限不足和重启恢复。使用真实旧版和外部服务的检查独立记录 |

每次候选版本先记录实际源码摘要、工具链与测试配置，执行格式检查、`go tool mygo vet .`、`CGO_ENABLED=0 GOWORK=off go test -count=1 -timeout=60m ./...` 及项目要求的竞态和各平台验证。测试脚本与说明不一致时逐项核对工作流。先处理所有失败再冻结版本。禁止以旧截图、开发版构建、跳过测试或手动勾选已验证来代替发布检查。

## 三、签名、公证与交付

1. 在干净的候选源码中生成容器助手，按项目的 `scripts/macoverlay` 配置 macOS 构建，核对每个目标架构。使用有效的 Developer ID Application、Hardened Runtime 和安全时间戳。检查最终程序的版本、标识、架构、权限、所有嵌套可执行文件与动态库签名。
2. 使用项目固定版本的 MyGo 构建工具。它支持通过本地 `macos.signingIdentity` 和 `macos.notarize.keychainProfile` 配置依次公证 App 与 DMG。使用已验证的本地安全入口。检查提交结果为 Accepted，保留提交记录。网络超时先查原提交，避免盲目重复上传。
3. 在制作 DMG 前完成 App 票据装订。用 `xcrun stapler validate`、`codesign --verify --deep --strict` 和 `spctl --assess --type execute` 验证。通过保留扩展属性的复制方式构造 DMG，签名最终 DMG 并单独公证，装订并验证 DMG 票据。验证磁盘映像、只读挂载后检查包内 App 签名与票据。对最终交付文件计算 SHA-256。
4. 核对标签解引用后的提交、全部必需 CI 结果、草稿附件名称、架构与摘要。公开 Release 后核对下载文件的 SHA-256、签名和 Gatekeeper 结果。分别记录已推送、CI 通过、Apple 接受、票据验证、GitHub 公开及下载验证状态。

## 四、首次候选的本地预检记录

本轮结论为不具备发布条件。记录对应新增本清单前的工作树。没有冻结候选提交、创建远端标签、提交公证或发布 Release。

| 项目 | 证据与结果 |
| --- | --- |
| 工作树 | `feat/professional-workflow`，基线 `93937cbf88ae3bdc9e6b15dc8076376682aace24`，124 个已跟踪文件修改，29 个新增文件。基线二进制差异加排序后的新增文件路径和内容的 SHA-256 为 `aeed8ebc065fea50f0822f335ed863fdd0a70155d07bfd954a7936a5fefed575` |
| 工具链 | Go 1.27.3 darwin/arm64，MyGo 工具 1.0.0-beta.15，替换库 v1.0.0-beta.11.0.20261224025838-cfe0d6cbff13 |
| 公证预检 | 本机存在有效 Developer ID Application 签名身份，ASC 公证接口只读查询成功。尚未验证正式包签名、Apple 接受、装订或 Gatekeeper |
| 静态检查 | gofmt、git diff --check 通过。MyGo vet 未通过，`internal/app/professional_changes.go:130` 在构建视图时直接读取宽度信号。修复后复测自动宽度和手动拖动 |
| 全量测试 | 本节前述全量命令，未要求 OpenSSH 必跑。internal/app 与 internal/repository 失败，internal/app/i18n 通过。256 个顶层测试失败，其中 129 个涉及原路径框或准备步骤，不能将每个测试都解释为独立产品缺陷 |
| 隔离复测 | 用临时 Git 配置排除全局签名者列表后 TestCommitSignatureWithSSHKeys 通过。TestCommitDetailsShowTheSignature 仍未显示有效和无效签名标识，必须恢复该能力。原全量结果仍为失败 |
| 发布来源 | 远端为用户的 fork，未发现已有版本标签和 Release。现有 mygo.json、releases.go、releases_package.go 仍指向上游，应用标识和单实例锁也沿用上游。仓库 Actions 密钥列表中未见 MYGO_UPDATER_PRIVATE_KEY。正式发布前重新核对配置和上传目标 |
| 未执行 | 竞态全套、必需的跨平台 CI、真实旧版升级与数据隔离、正式打包签名、App 和 DMG 公证装订、GitHub 上传发布及下载验证 |

### 第 11 轮更新

首发标签定为 `v0.1.0`。本地元数据使用 `ugitgo`、`0.1.0` 和 `dev.misswell.ugitgo`。发布页指向本项目 fork，自动安装更新保持关闭，直到配置独立更新签名。旧应用的数据只做一次非覆盖迁移，不读取或删除旧钥匙串服务中的凭据。新应用登录需重新授权。

第 9 轮 MyGo vet 通过。第 10 轮数据目录与翻译测试通过，正式源码因检查更新调用了不存在的方法而未通过编译。第 11 轮已修复并重新编译，筛选的版本、命令、更新、钥匙串及迁移等用例中 22 项通过，3 项语言服务安装用例因架构或外部下载条件跳过。详见同期逐页对照记录。仍有失败用例和合并阻断，不得将这批记录当作正式包的验证结果。

## 五、v0.1.1 回归清单

v0.1.0 预发布对应提交 `b1aed273`。该版本本地全量检查有六项失败，GitHub 未创建 CI 运行记录。以下项目在后续版本中继续核验。发布时按实际提交报告本地全量测试、远端 CI 和两个公证结果。

| 触发条件 | 预期行为及测试 | 需要在实际应用核对 |
| --- | --- | --- |
| 从变更列表放弃在编辑器中新建的文件 | 会话正确提供 Diff，编辑器关闭并刷新目录树。TestChangesDiscardOfEditorCreatedFileClosesTabAndRefreshesTree | 仅在隔离仓库确认新文件和其他编辑互不影响 |
| 窄分栏中点击行号和浮动操作条 | 点击空隙可多选，放弃块需先确认且只操作目标工作树块。TestClickingLineNumbersAutomaticallyEntersMultipleSelection、TestDiscardHunkConfirmsThenReversesOnlyTheWorktreeHunk | 窄窗、高分屏下复查命中区域及取消 |
| 在提交框内嵌按钮处向下移动 | 下方提交行可达，概览、历史向上导航不被改变。TestEveryRegionOfEveryPageIsReachableWithTheArrows、TestKeyboardUpClimbsFromTheOverviewCards、TestKeyboardCommitPageRowsOfButtons | 键盘按焦点顺序走完变更页 |
| 在窄栏行评论中切换 Markdown 与富文本 | 标签能点击，编辑区下一帧可输入。TestLineCommentChangesEditorAtOnce | 有权限的托管服务中复查草稿与图片上传 |
| 读取系统内存或停止背景场景 | 触页增加的占用可见，背景停用后画面与静止基准一致。TestDarwinFootprintIsRead、TestBackdropScenesDrawAndRest、TestBackdropStaysOutOfLightThemes | 核对实时状态读数、窗口切换、深浅主题 |
| 从历史或变更页按 ⌘B，筛选后检出、合并或取消 | 分支行可访问，工作树占用时禁止切换。Esc 返回原页，合并需经确认。TestParityBranchSwitch 系列、TestUGitWorkspaceAndBranchShortcuts | 复查原生快捷键、焦点恢复及分支切换 |
| 专业布局打开变更或改变主题 | 1864 × 1050 整窗内待提交标题约 y470，UGit Dark 已选行背景 #3c3c3c，手动分隔条与其他主题不受影响。TestParityProfessionalChanges 系列 | 检查高分屏和小窗口下的颜色及可读性 |

第 35 轮编译、MyGo vet 和 22 项专项验收通过，覆盖分支搜索、快捷键、完整框架的分栏坐标与颜色、共享样式和翻译。第 30 轮的内存及背景三项检查各执行三次，均通过。最终全量结果和签名包检查另随版本记录。

## 六、跨平台回归

候选 `9f0ee1a2` 的 macOS 本地全量通过。签名包内按 ⌘B 搜索并检出 feature/demo，已从隔离仓库的 reflog 核验。GitHub Actions 运行 51808178968 暴露出以下平台差异，因此保留该候选的草稿。

| 触发条件 | 验证入口与预期行为 |
| --- | --- |
| 非 macOS 上 Cmd 与 Ctrl 重合 | TestConflictedPatchPreviewOnlyDismissesWithoutApplying、TestParityScheduleHomeAndShortcutEntry、TestParityBranchSwitchRelativeTimeAndUserBinding。Ctrl+I 保留补丁导入，冲突不可应用，自定义快捷键优先 |
| 变更树上移或从点击切回键盘 | TestKeyboardChangesHeaderButtonsAreReachable、TestKeyboardUpFromTheChangesTreeNeverDropsTheFocus、TestKeyboardMovedFocusRingsTheButtonAfterAClick、TestKeyboardUpClimbsToTheToolbarAndTheTabStrip。焦点应经过变更工具栏再到仓库工具栏和页签 |
| 历史搜索已生效且清除按钮出现 | TestHistoryFilterNarrowsTheCommitList、TestCommitHeaderClearsEveryFilter。历史菜单仍可打开高级筛选、清空条件，详情菜单与列表菜单各自可定位 |
| jj 0.48.0 的工作副本和分叉变更 | TestJJRepositoryOpensWithJJHistory、TestJJMergeAndDivergentInWindow。历史列表显示 Working copy 和 Divergent，未安装 jj 的环境不能代替此项集成验收 |

## 七、v0.1.3 专业布局问题回归

以下是当前源码对应的待执行回归清单，不代表这些用例在最终候选上已经通过。曾有测试运行快照出现分支抽屉、历史工具栏、窄窗口、模板输入及自动合并用例失败或超时；源码和测试随后仍在变化，必须在冻结的候选上复跑并分别记录失败、修复和实机结果。测试名是入口，不是实机通过的证据。

| 真实问题或触发条件 | 对应用例与复核重点 |
| --- | --- |
| 仓库分组或别名在取消、失败时提前写入；新建时覆盖已有初始文件或通过软链越界 | `TestProfessionalOpenPersistsGroupAndAliasAfterSuccess`、`TestProfessionalPendingGroupDoesNotChangeFailedOrCanceledOpen`、`TestProfessionalInitialFilesConflictHasNoSideEffects`、`TestProfessionalInitialFilesRejectSymlinksAndRollbackFailure`、`TestProfessionalInitialFilesOnlyWriteSelected`。另核对普通新建路径、取消和失败后原文件 |
| 网格与目录抽屉在窄窗相互挤压，分支按钮和抽屉筛选目标混淆 | `TestProfessionalCompactWorkspaceTreeAndGrid`、`TestProfessionalWideWorkspaceKeepsTreeChoiceAcrossPages`、`TestProfessionalBranchSwitchAnchoredPopoverAndSelectedMerge`、`TestProfessionalBranchDrawerNestedLocalAndRemoteRefs`、`TestProfessionalBranchDrawerKeyboardFolderCannotTargetPreviousBranch`、`TestProfessionalBranchDrawerHonorsDoubleClickPreference`。复核真实窗口命中、焦点、完整分支名与取消 |
| 历史文件筛选或大小异步结果串到另一提交；窄栏丢失工具 | `TestProfessionalHistoryFileTypeFilterInteraction`、`TestProfessionalHistorySizeSwitchRejectsLateCommitResult`、`TestProfessionalHistoryDetailToolbarSharesOneRow`、`TestProfessionalHistoryNarrowDetailKeepsActionsInMore`。复核平铺、树形及筛选清除 |
| 差异标题误报编码或换行，切文件显示旧信息，软链读取越界 | `TestProfessionalDiffHeaderLayoutAndOptions`、`TestProfessionalDiffHeaderReturnsAfterConflictSelection`、`TestProfessionalDiffMetadataUsesCompleteContent`、`TestProfessionalDiffMetadataConservativeCases`、`TestProfessionalDiffMetadataViewSwitchesFiles`、`TestProfessionalDiffMetadataRejectsIntermediateSymlinkEscape`。检查二进制、缺失、超大、远程与不完整差异均不猜测；复核经典差异及全部原工具 |
| 冲突通栏、最后冲突的主动自动提交及安全回退 | `TestProfessionalConflictShellBannerAndNavigation`、`TestProfessionalConflictDetailKeepsRoomWithAnOpenTree`、`TestProfessionalMergeAutoDefaultOffDoesNotCommit`、`TestProfessionalMergeAutoRealCheckboxAndConflictResolution`、`TestProfessionalMergeAutoRealInteractionRejectsNewStaging`、`TestProfessionalMergeAutoAbortDoesNotReuseOptInForSameMerge`。仓库层另跑 `TestProfessionalMergeAutoRejectsChangedIndex`、`TestProfessionalMergeAutoHookFailureAllowsManualRetry`、`TestProfessionalMergeAutoRejectsExternalIndexChangeDuringHook`、`TestProfessionalMergeAutoRejectsConcurrentHeadMovement`。仅本地 Git 普通合并恰好剩一个冲突时可主动勾选，默认关闭；无法验证时手动检查并提交，不自动推送 |
| 模板保存作用域、全选输入及恢复后的草稿被合并消息覆盖 | `TestProfessionalCommitTemplateResolutionAndPersistence`、`TestProfessionalCommitTemplateEditing`、`TestProfessionalRepositoryTemplateSaveAndCancelStayScoped`、`TestCommitTemplateEditedThenRestoredSurvivesMerge`、`TestCommitTemplateFormEditRestoredBeforeMerge`、`TestCommitTemplateActualInputSurvivesMerge`、`TestCommitTemplateDirectAmendAndNoHooksDoNotUseTemplate`、`TestCommitTemplateKeepsManualDraftsPerRepository`。验证跨平台全选、个人回退、仓库优先、空草稿、修订和钩子 |
| 设置、定时任务或表格比较的作用域、窄窗和取消 | `TestProfessionalSettingsNavigationAndSearchInteraction`、`TestProfessionalSettingsPatternCancelKeepsRepositoryScope`、`TestParitySchedulePageScopeFormCancelDelete`、`TestParityScheduleLocalBareRemoteSafety`、`TestProfessionalScheduleListAndFormResponsive`、`TestParityTableComparePageRealFilesCompareExport`、`TestParityTableCompareInputLimits`、`TestParityTableCompareAsyncCancellationDropsStaleResult`、`TestProfessionalTableCompareOrderAndNarrowFields`。另核对独立标签、真实文件、取消与原文件不变 |

运行时同时保留经典布局、分块暂存、工作树、SSH、容器、jj、编辑器、快捷键、钩子和恢复能力的既有回归。未配置的企业服务、TMR、SVN 和外部服务分别标记为未验证，不能用本地替身冒充服务验收。发布前仍须完成全量、跨平台适用项、正式包签名和公证等前述门禁，并区分构建、公证、上传、发布及下载验证。

## 八、仓库改名、GitHub 克隆和紧凑窗口回归

- 发布仓库为 [misswell/ugitgo](https://github.com/misswell/ugitgo)，仓库 ID 为 `1510188118`。核对 origin、主页、Release API 和下载校验。旧地址的 GitHub 重定向不能代替更新项目内链接。上游 Go 模块路径保持不变。
- 以本机 UGit 5.56.0 Community 的可用页面为参照。隔离配置下，设置 → 账户 → 添加 Github 后，克隆的二级栏才显示 github.com。选择未登录的 github.com 后，先点登录，再确认是否用浏览器登录。取消应返回同一页。ugitgo 保留 GitHub CLI 和具名托管配置，未配置时也能从公开站点进入。不得把模拟身份测试记为真实 OAuth 授权。
- 同一公开仓库实测记录见 [逐页对照](ugitgo-parity-CN.md)。每次发布前在两份独立目录复查 HTTPS 克隆结果。核对 `git remote get-url origin`、`git rev-parse HEAD`、分支及工作区。不要在用户工作目录测试取消、覆盖或清理。
- 打包时先签名内嵌的 `libghostty-vt.dylib`，检查 Developer ID 和时间戳，再签外层 App。旧候选曾因该库缺少正式签名被 Apple 拒绝。App 和 DMG 均须取得对应候选自己的 Accepted 和装订验证。校验文件只写附件文件名，在独立下载目录运行 `shasum -a 256 -c`。

| 触发条件 | 应有行为与自动化入口 | 仍需实机核验 |
| --- | --- | --- |
| 1024 × 660 首页与克隆表单 | 首页三栏，输入框与分隔线间保留留白。TestProfessionalHomeThreeColumnsAt1024AndResponsiveWidths、TestProfessionalManagerCompactColumnsAndCloneForm | 缩放、焦点环、长路径、窗口恢复 |
| 从仓库或新标签按 ⌘⇧O | 直达 URL (Git)，编辑器、终端、自定义绑定优先。TestProfessionalCloneShortcut 系列 | 系统菜单与键盘分别触发 |
| 选择 GitHub、取消授权、切换账号 | 已保存凭据不可用时不静默切换身份。登录与列仓库各自取消，清除过期回调。TestProfessionalGitHub 系列 | 空配置、登录成功、过期凭据、没有网络及受限账户 |
| 克隆进度、子模块与目标目录 | 仅专业完整非稀疏克隆默认递归，可关闭。阻止危险传输，保留手改父目录，不覆盖非空目录。TestCloneRepositoryRecursiveSubmodulesAndUnsafeTransports、TestProfessionalClonePickerUsesEditedParent | 真实网络断连、取消、再次打开与恢复 |
| 变更、冲突与历史 | 待提交不误改索引，搜索或折叠不阻止定位冲突，筛选后预览正确路径。TestProfessionalReview 系列 | 隔离仓库核对工作树、索引和提交范围 |
| 目录树刷新、拖动和网格重排 | 已展开目录重新读取，窄窗调整后仍定位选中项。TestProfessionalWorkspaceTreeRefreshReadsExpandedLevels、TestProfessionalWorkspaceGridFollowsSelectionAcrossWidths | 高分屏和大目录滚动定位 |
| 账户页添加与编辑 | 新建平台不改变已有仓库绑定，再次使用相同账户不解绑。TestProfessionalSettingsAccount 系列 | 保存后重启、账户切换、删除取消 |
