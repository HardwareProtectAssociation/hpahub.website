<script>
  import { onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { locale, t } from './i18n.js';
  import { difficultyRank, levelRank } from './tiers.js';
  import RedactedText from './RedactedText.svelte';
  import Select from './Select.svelte';
  import MarkdownContent from './MarkdownContent.svelte';
  import CardCanvas from './CardCanvas.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';
  import timelineTestProjectData from './project-timeline-test-data.json';
  export let pathname;
  export let token = '';
  let data = null;
  let projectVersions = [];
  let latestProjectVersion = 1;
  let selectedProjectVersion = '';
  let selectedProjectVersionEditor = '';
  let projectVersionSnapshot = null;
  let projectVersionLoading = false;
  let projectVersionError = '';
  let home = null;
  let error = '';
  let skillError = '';
  let applyMessage = '';
  let applyProfession = '';
  let identityOptions = [];
  let applyTime = '';
  let applyAbility = '';
  let applyError = '';
  let applyNotice = '';
  let applying = false;
  let acceptTerms = false;
  let management = null, managementError = '', managementBusy = false;
  let leaveReason = '';
  let leaveBusy = false;
  let leaveError = '';
  let showLeaveForm = false;
  let removalReason = '';
  let removalTarget = '';
  let followBusy = false;
  let followError = '';
  let improvementMessage = '';
  let improvementError = '';
  let improvementNotice = '';
  let improving = false;
  let completionMessage = '';
  let completionBusy = false;
  let completionError = '';
  let relationBusy = '';
  let relationError = '';
  let projectContentTab = 'content';
  const timelineTestProjectId = 'nb6bjx38dfykgu8';
  const timelineTestProjectEnabled = import.meta.env.DEV && pathname.split('/').filter(Boolean)[1] === timelineTestProjectId;
  function timelineLocalDate(timestamp) {
    const parts = Object.fromEntries(new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date(timestamp)).map((part) => [part.type, part.value]));
    return `${parts.year}-${parts.month}-${parts.day}`;
  }
  const timelineDayMs = 24 * 60 * 60 * 1000;
  const timelineTodayDate = timelineLocalDate(Date.now());
  const timelineTodayStart = Date.parse(`${timelineTodayDate}T00:00:00+08:00`);
  const timelineTodayAt = `${timelineTodayDate}T00:00:00+08:00`;
  const timelineStart = timelineTestProjectEnabled ? Date.parse(`${timelineTestProjectData.start}T00:00:00+08:00`) : timelineTodayStart - 10 * timelineDayMs;
  const timelineEnd = timelineTestProjectEnabled ? Date.parse(`${timelineTestProjectData.end}T00:00:00+08:00`) : timelineTodayStart + 10 * timelineDayMs;
  const timelineTicks = [timelineStart, timelineStart + (timelineEnd - timelineStart) / 3, timelineStart + (timelineEnd - timelineStart) * 2 / 3, timelineEnd].map((time) => new Date(time).toISOString());
  const timelineDayTicks = Array.from({ length: Math.round((timelineEnd - timelineStart) / timelineDayMs) + 1 }, (_, day) => new Date(timelineStart + day * timelineDayMs).toISOString());
  const timelineBranchColors = ['#6D28D9', '#7C3AED', '#8B5CF6', '#A78BFA', '#4338CA', '#4F46E5', '#6366F1', '#1E40AF', '#1D4ED8', '#2563EB', '#3B82F6', '#60A5FA', '#075985', '#0284C7', '#0EA5E9', '#06B6D4', '#D97706', '#F59E0B', '#EAB308', '#FBBF24'];
  const timelineLaneStep = 88;
  const timelineLegacyColors = { mint: '#57a77a', peach: '#d47e51', lilac: '#9271bd', blue: '#5485c0' };
  let timelineCycleMode = 'fixed';
  let timelineSequence = 5;
  let timelineEventFormOpen = false;
  let timelineManagerOpen = false;
  let timelineEventKind = 'independent';
  let timelineEventParentId = timelineTestProjectEnabled ? 'T08' : '3';
  let timelineEventColor = timelineBranchColors[0];
  let timelineEventTitle = '';
  let timelineEventStartedAt = timelineInputValue(0, 9);
  let timelineEventExpectedEndAt = timelineInputValue(4, 17);
  let timelineEventFormError = '';
  let timelineManageBranchId = timelineTestProjectEnabled ? 'T08' : '3';
  let timelineManageAction = 'progress';
  let timelineManageEventAt = '';
  let timelineManageStatus = 'smooth';
  let timelineProgressTitle = '';
  let timelineProgressAt = timelineInputValue(0, 10);
  let timelineProgressComment = '';
  let timelineProgressCompletes = false;
  let timelineManageError = '';
  const timelineTestAssignees = {
    planning: { name: '林岚', initials: '岚' }, hardware: { name: '林岚', initials: '岚' }, procurement: { name: '林岚', initials: '岚' }, logistics: { name: '林岚', initials: '岚' },
    manufacturing: { name: '周禾', initials: '禾' }, mechanical: { name: '周禾', initials: '禾' }, assembly: { name: '周禾', initials: '禾' },
    firmware: { name: '陈屿', initials: '屿' }, software: { name: '陈屿', initials: '屿' },
  };
  const timelineTestCategoryNames = { planning: '计划', hardware: '硬件', procurement: '采购', logistics: '物流', manufacturing: '制造', firmware: '固件', software: '软件', mechanical: '结构', assembly: '装配' };
  const timelineTestMemberColors = { 林岚: timelineBranchColors[17], 周禾: timelineBranchColors[2], 陈屿: timelineBranchColors[15] };
  const timelineTechnicalCategories = new Set(['planning', 'hardware', 'manufacturing', 'firmware', 'software', 'mechanical', 'assembly']);
  function timelineCategoryZone(category) { return timelineTechnicalCategories.has(category) ? 'technical' : 'auxiliary'; }
  function timelineTaskTimestamp(date, hour) {
    return new Date(`${date}T${String(hour).padStart(2, '0')}:00:00+08:00`).toISOString();
  }
  function timelineImportedBranches() {
    const tasksById = new Map(timelineTestProjectData.tasks.map((task) => [task.id, task]));
    const memberColors = new Map(timelineTestProjectData.tasks.map((task) => [task.id, timelineTestMemberColors[timelineTestAssignees[task.category]?.name] || timelineBranchColors[0]]));
    const laneEnds = { technical: [], auxiliary: [] };
    const lanes = new Map();
    [...timelineTestProjectData.tasks].sort((left, right) => left.start.localeCompare(right.start) || left.end.localeCompare(right.end)).forEach((task) => {
      const zone = timelineCategoryZone(task.category);
      let laneIndex = laneEnds[zone].findIndex((laneEnd) => laneEnd < task.start);
      if (laneIndex < 0) laneIndex = laneEnds[zone].length;
      laneEnds[zone][laneIndex] = task.end;
      lanes.set(task.id, { zone, laneIndex });
    });
    return timelineTestProjectData.tasks.map((task) => {
      const progress = Number(task.progress) || 0;
      const dependencies = task.dependencies || [];
      const finishToStartDependencies = dependencies.filter((dependency) => dependency.type === 'FS');
      const unresolvedDependencies = finishToStartDependencies.filter((dependency) => Number(tasksById.get(dependency.id)?.progress) < 100);
      const status = progress >= 100 ? 'completed' : progress > 0 ? 'active' : unresolvedDependencies.length ? 'waiting' : 'planned';
      const assignee = timelineTestAssignees[task.category] || { name: '项目成员', initials: '员' };
      const startAt = timelineTaskTimestamp(task.start, 9);
      const endAt = timelineTaskTimestamp(task.end, 17);
      const dependencyText = dependencies.map((dependency) => {
        const predecessor = tasksById.get(dependency.id);
        return `${predecessor?.name || dependency.id} (${dependency.type}${dependency.lag ? ` +${dependency.lag}d` : ''})`;
      }).join('、');
      const comment = `${timelineTestCategoryNames[task.category] || task.category} · 进度 ${progress}%${dependencyText ? ` · 前置：${dependencyText}` : ''}`;
      const events = status === 'waiting' ? [] : [{ at: startAt, title: progress > 0 ? '开始任务' : '预计开始', comment, custom: true, titleKey: progress === 0, planned: progress === 0, status: progress > 0 ? 'completed' : 'smooth', startMarker: true }];
      if (status === 'completed') events.push({ at: endAt, title: '任务完成', comment, custom: true, status: 'completed', completion: true, endMarker: true });
      else events.push({ at: endAt, title: '预计完成', comment, custom: true, planned: true, completion: true, status: 'smooth' });
      const unresolvedDependency = unresolvedDependencies[0] || finishToStartDependencies[0];
      return {
        id: task.id, sourceId: task.id, side: 'right', zone: lanes.get(task.id).zone, lane: lanes.get(task.id).laneIndex, name: assignee.name, initials: assignee.initials,
        color: 'custom', colorHex: memberColors.get(task.id), title: task.name, customTitle: true,
        category: task.category, progress, dependencies, kind: finishToStartDependencies.length ? 'continuous' : 'independent', status,
        startedAt: status === 'waiting' ? '' : startAt, endedAt: status === 'completed' ? endAt : '',
        plannedStartAt: status === 'waiting' ? startAt : '', expectedEndAt: status === 'completed' ? '' : endAt,
        dependsOn: status === 'waiting' ? unresolvedDependency?.id : undefined, collapsed: false, events,
      };
    });
  }
  let demoTimelineBranches = timelineTestProjectEnabled ? timelineImportedBranches() : [
    { id: 1, side: 'right', lane: 20, name: '林岚', initials: '岚', color: 'mint', title: '设计主控板', kind: 'independent', status: 'completed', startedAt: timelineSampleTime(-9, 9, 15), endedAt: timelineSampleTime(-6, 18), events: [
      { at: timelineSampleTime(-9, 9, 15), title: '拆分电路设计任务', comment: '先完成供电与接口方案。', status: 'completed' },
      { at: timelineSampleTime(-7, 16, 40), title: '提交原理图初稿', comment: '接口定义已同步给固件组。', status: 'completed' },
      { at: timelineSampleTime(-7, 19, 20), title: '确认接口封装清单', comment: '和结构组核对了连接器规格。', status: 'completed' },
      { at: timelineSampleTime(-6, 11, 30), title: '完成设计评审', comment: '评审通过，进入打样。', status: 'completed' },
    ] },
    { id: 2, side: 'right', lane: 41, name: '周禾', initials: '禾', color: 'peach', title: '机身结构打样', kind: 'independent', status: 'completed', startedAt: timelineSampleTime(-7, 14, 20), endedAt: timelineSampleTime(-1, 17, 45), events: [
      { at: timelineSampleTime(-7, 14, 20), title: '建立三维结构模型', comment: '预留主板安装和走线空间。', status: 'completed' },
      { at: timelineSampleTime(-4, 10, 30), title: '打印第一版外壳', comment: '准备检查卡扣和装配间隙。', status: 'completed' },
      { at: timelineSampleTime(-1, 16, 10), title: '完成装配测试', comment: '调整卡扣后，结构方案定稿。', status: 'completed' },
    ] },
    { id: 3, side: 'right', lane: 62, name: '陈屿', initials: '屿', color: 'lilac', title: '固件基础功能', kind: 'independent', status: 'active', startedAt: timelineSampleTime(-3, 8, 50), endedAt: '', collapsed: false, events: [
      { at: timelineSampleTime(-3, 8, 50), title: '搭建固件工程框架', comment: '基础构建流程已跑通。', status: 'completed' },
      { at: timelineSampleTime(-1, 20, 15), title: '调通传感器驱动', comment: '传感器采样偶发丢包，正在定位。', status: 'blocked' },
      { at: timelineSampleTime(0, 11, 30), title: '完成传感器采样稳定性测试', comment: '连续运行测试通过，进入软硬件联调。', status: 'smooth' },
      { at: timelineSampleTime(2, 9, 40), title: '开始软硬件联调', comment: '需要结构组协助确认主板样件到位时间。', planned: true, status: 'smooth' },
      { at: timelineSampleTime(4, 14), title: '完成固件联调', comment: '预计与主板完成接口联调。', planned: true, completion: true, status: 'smooth' },
    ] },
    { id: 5, side: 'right', lane: 83, name: '林岚', initials: '岚', color: 'lilac', title: '后续整机联调', kind: 'continuous', status: 'waiting', dependsOn: 3, plannedStartAt: timelineSampleTime(5, 12), expectedEndAt: timelineSampleTime(10, 17), startedAt: '', endedAt: '', events: [] },
  ];
  let timelineLayout = { positions: new Map(), height: 1760 };
  let timelineZoneLanes = { technical: new Set(), auxiliary: new Set() };
  let timelineDaySpacing = 32;
  $: timelineZoneLanes = timelineVisibleZoneLanes(demoTimelineBranches);
  $: timelineLayout = timelineDayLayout(demoTimelineBranches, timelineDaySpacing);
  $: timelineParticipantItems = [...new Map(demoTimelineBranches.map((branch) => [branch.name, { name: branch.name, initials: branch.initials, color: timelineBranchColor(branch) }])).values()];
  let activeTab = 'completed';
  let loading = true;
  let errorParams = {};
  let projectOffset = 0;
  let projectHasMore = false;
  let projectPageLoading = false;
  let projectPageError = '';
  let memberOffset = 0;
  let memberHasMore = false;
  let memberLoading = false;
  const parts = pathname.split('/').filter(Boolean);
  const section = parts[0];
  const id = parts[1];
  const pageAction = parts[2];
  const translate = (key, params = {}) => get(t)(key, params);
  function timelineBranchColor(branch) { return branch.colorHex || timelineLegacyColors[branch.color] || timelineLegacyColors.blue; }
  function timelineEventParentColor() {
    const parent = demoTimelineBranches.find((branch) => String(branch.id) === timelineEventParentId);
    return parent ? timelineBranchColor(parent) : timelineEventColor;
  }
  function timelineSampleTime(dayOffset, hour = 0, minute = 0) {
    return new Date(timelineTodayStart + dayOffset * timelineDayMs + hour * 60 * 60 * 1000 + minute * 60 * 1000).toISOString();
  }
  function timelineInputValue(dayOffset, hour = 0) {
    return `${timelineDayKey(timelineSampleTime(dayOffset, hour))}T${String(hour).padStart(2, '0')}:00`;
  }
  function timelineBranchFutureStart(branch) {
    const startAt = timelineBranchStart(branch);
    return Date.parse(startAt) > timelineTodayStart ? startAt : timelineTodayAt;
  }
  function timelineBranchSolidEnd(branch) {
    return branch.endedAt || (branch.status === 'active' ? timelineBranchFutureStart(branch) : branch.startedAt);
  }
  function timelineBranchDisplayEnd(branch) {
    if (branch.endedAt) return branch.endedAt;
    return timelineForecastCompletion(branch)?.at || branch.expectedEndAt || timelineTodayAt;
  }
  function timelinePosition(timestamp) {
    const time = timestamp ? Date.parse(`${timelineDayKey(timestamp)}T00:00:00+08:00`) : timelineStart;
    const index = Number.isFinite(time) ? Math.max(0, Math.min(timelineDayTicks.length - 1, Math.round((time - timelineStart) / timelineDayMs))) : 0;
    return `${timelineLayout.positions.get(timelineDayKey(timelineDayTicks[index])) || 0}px`;
  }
  function timelineDayLayout(branches, daySpacing) {
    const positions = new Map();
    let height = 100;
    timelineDayTicks.forEach((tick) => {
      const day = timelineDayKey(tick);
      const concurrentEvents = branches.filter((branch) => {
        const start = timelineDayKey(branch.startedAt || branch.plannedStartAt || timelineTicks[0]);
        const end = timelineDayKey(branch.endedAt || branch.expectedEndAt || timelineTicks[3]);
        return start <= day && end >= day;
      }).length;
      positions.set(day, height);
      height += daySpacing + Math.min(24, Math.max(0, concurrentEvents - 2) * 6);
    });
    return { positions, height };
  }
  function timelineDayKey(timestamp) {
    const parts = Object.fromEntries(new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date(timestamp)).map((part) => [part.type, part.value]));
    return `${parts.year}-${parts.month}-${parts.day}`;
  }
  function timelineEventGroups(branch) {
    const groups = new Map();
    branch.events.filter((event) => !event.startMarker && !event.endMarker).forEach((event) => {
      const day = timelineDayKey(event.at);
      if (!groups.has(day)) groups.set(day, { day, at: event.at, events: [] });
      groups.get(day).events.push(event);
    });
    return [...groups.values()]
      .map((group) => ({ ...group, events: group.events.sort((left, right) => Date.parse(left.at) - Date.parse(right.at)) }))
      .sort((left, right) => left.day.localeCompare(right.day));
  }
  function timelineEventGroupStatus(group) {
    return ['help', 'blocked', 'smooth', 'completed'].find((status) => group.events.some((event) => event.status === status)) || 'smooth';
  }
  function timelineEventGroupPlanned(group) { return group.events.every((event) => event.planned); }
  function timelineEventGroupPlannedCompletion(group) { return group.events.some((event) => event.planned && event.completion); }
  function timelineMainAxisSegments(branches) {
    const rows = new Map();
    const addEndpoint = (branch, at) => {
      if (!at) return;
      const day = timelineDayKey(at);
      if (day === timelineTodayDate) return;
      if (!rows.has(day)) rows.set(day, new Map());
      rows.get(day).set(String(branch.id), { id: branch.id, lane: timelineDisplayLane(branch), color: timelineBranchColor(branch) });
    };
    branches.filter((branch) => branch.status !== 'waiting').forEach((branch) => {
      const eventGroups = timelineEventGroups(branch);
      const plannedCompletionDays = new Set(eventGroups.filter(timelineEventGroupPlannedCompletion).map((group) => group.day));
      const addBranchEndpoint = (at) => {
        if (at && !plannedCompletionDays.has(timelineDayKey(at))) addEndpoint(branch, at);
      };
      addBranchEndpoint(branch.startedAt);
      addBranchEndpoint(branch.endedAt);
      if (!branch.collapsed) eventGroups.filter((group) => !timelineEventGroupPlannedCompletion(group)).forEach((group) => addBranchEndpoint(group.at));
    });
    return [...rows].flatMap(([day, endpoints]) => {
      let previousLane = null;
      return [...endpoints.values()].sort((left, right) => left.lane - right.lane).map((endpoint) => {
        const segment = {
          key: `${day}:${endpoint.id}`,
          day,
          color: endpoint.color,
          left: previousLane === null ? 'var(--axis-x)' : `max(var(--axis-x), ${previousLane}px)`,
          width: previousLane === null
            ? `max(0px, calc(${endpoint.lane}px - var(--axis-x)))`
            : `max(0px, calc(${endpoint.lane}px - max(var(--axis-x), ${previousLane}px)))`,
        };
        previousLane = endpoint.lane;
        return segment;
      });
    });
  }
  function timelineTime(timestamp) {
    return new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Shanghai', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(new Date(timestamp));
  }
  function timelineDate(timestamp) {
    const parts = Object.fromEntries(new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Shanghai', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).formatToParts(new Date(timestamp)).map((part) => [part.type, part.value]));
    return `${parts.month}/${parts.day} ${parts.hour}:${parts.minute}`;
  }
  function timelineDay(timestamp) { return timelineDate(timestamp).slice(0, 5); }
  function timelineWaitingParentPoint(branch, waitingBranch) {
    const dependency = waitingBranch.dependencies?.find((item) => String(item.id) === String(branch.id));
    if (dependency?.type === 'SS') return new Date(Date.parse(branch.startedAt) + Number(dependency.lag || 0) * timelineDayMs).toISOString();
    return branch.endedAt || timelineForecastCompletion(branch)?.at || branch.events.filter((event) => !event.planned).at(-1)?.at || branch.startedAt || branch.expectedEndAt;
  }
  function timelineWaitingPoint(branch, waitingBranch) {
    const parentPointAt = timelineWaitingParentPoint(branch, waitingBranch) || waitingBranch.plannedStartAt || timelineTodayAt;
    const parentPoint = Date.parse(parentPointAt);
    return Date.parse(waitingBranch.plannedStartAt || parentPointAt) > parentPoint ? waitingBranch.plannedStartAt : parentPointAt;
  }
  function timelineForecastCompletion(branch) {
    return branch.events.find((event) => event.planned && event.completion);
  }
  function timelineForecastEnd(branch) {
    return timelineForecastCompletion(branch)?.at || branch.expectedEndAt || timelineTodayAt;
  }
  function timelineForecastLabel(branch, completionLabel, expectedEndLabel, deadlineLabel, longTermLabel, unspecifiedLabel) {
    if (timelineForecastCompletion(branch)) return `${completionLabel} ${timelineDate(timelineForecastEnd(branch))}`;
    if (branch.expectedEndAt) return `${expectedEndLabel} ${timelineDate(timelineForecastEnd(branch))}`;
    return timelineCycleMode === 'fixed'
      ? `${deadlineLabel} ${timelineDate(timelineTicks[3])}`
      : timelineCycleMode === 'long-term' ? longTermLabel : unspecifiedLabel;
  }
  function timelineInputTimestamp(value) {
    return value ? new Date(`${value}:00+08:00`).toISOString() : '';
  }
  function timelineLane(zone) {
    const used = new Set(demoTimelineBranches.filter((branch) => timelineBranchZone(branch) === zone).map((branch) => branch.lane));
    let lane = 0;
    while (used.has(lane)) lane += 1;
    return lane;
  }
  function timelineDisplayLane(branch) {
    const zone = timelineBranchZone(branch);
    const zoneStart = zone === 'technical' ? 184 : timelineZoneStart('auxiliary');
    if (branch.collapsed) {
      const collapsedBefore = demoTimelineBranches
        .filter((item) => timelineBranchZone(item) === zone && item.collapsed)
        .sort(timelineBranchStartOrder)
        .findIndex((item) => item.id === branch.id);
      return (zone === 'technical' ? 184 : zoneStart) + collapsedBefore * 36;
    }
    if (branch.status === 'waiting') {
      const dependencyId = branch.dependsOn || branch.dependencies?.find((dependency) => dependency.type === 'FS')?.id;
      const parent = demoTimelineBranches.find((item) => String(item.id) === String(dependencyId));
      if (parent && timelineBranchZone(parent) === zone && timelineCanContinueInLane(parent, branch)) return timelineDisplayLane(parent);
    }
    const expandedBefore = timelineExpandedZoneBranches(zone).findIndex((item) => item.id === branch.id);
    return zoneStart + expandedBefore * timelineLaneStep;
  }
  function timelineCanContinueInLane(parent, waitingBranch) {
    const intervalOverlaps = (left, right) => {
      const leftStart = timelineDayKey(timelineBranchStart(left));
      const leftEnd = timelineDayKey(timelineBranchDisplayEnd(left));
      const rightStart = timelineDayKey(timelineBranchStart(right));
      const rightEnd = timelineDayKey(timelineBranchDisplayEnd(right));
      return leftStart <= rightEnd && rightStart <= leftEnd;
    };
    if (intervalOverlaps(parent, waitingBranch)) return false;
    return !demoTimelineBranches.some((item) => {
      if (item.id === waitingBranch.id || item.status !== 'waiting' || timelineBranchZone(item) !== timelineBranchZone(parent)) return false;
      const dependencyId = item.dependsOn || item.dependencies?.find((dependency) => dependency.type === 'FS')?.id;
      return String(dependencyId) === String(parent.id) && intervalOverlaps(item, waitingBranch);
    });
  }
  function timelineExpandedZoneBranches(zone) {
    const branches = demoTimelineBranches.filter((item) => timelineBranchZone(item) === zone && (item.status !== 'waiting' || timelineTestProjectEnabled) && !item.collapsed);
    const waiting = branches.filter((item) => item.status === 'waiting').sort(timelineBranchStartOrder);
    const children = new Map();
    for (const branch of waiting) {
      const dependencyId = branch.dependsOn || branch.dependencies?.find((dependency) => dependency.type === 'FS')?.id;
      const parent = branches.find((item) => String(item.id) === String(dependencyId));
      if (!parent) continue;
      const key = String(parent.id);
      children.set(key, [...(children.get(key) || []), branch]);
    }
    for (const siblings of children.values()) siblings.sort(timelineBranchStartOrder);

    const ordered = [];
    const visited = new Set();
    const appendWithWaitingChildren = (branch) => {
      const key = String(branch.id);
      if (visited.has(key)) return;
      visited.add(key);
      ordered.push(branch);
      (children.get(key) || []).forEach(appendWithWaitingChildren);
    };
    branches.filter((item) => item.status !== 'waiting').sort(timelineBranchStartOrder).forEach(appendWithWaitingChildren);
    waiting.forEach(appendWithWaitingChildren);
    return ordered;
  }
  function timelineDisplayLaneCount() {
    return Math.max(1, timelineZoneLanes.technical.size) + Math.max(1, timelineZoneLanes.auxiliary.size) + 1;
  }
  function timelineBranchZone(branch) {
    return branch.zone || (branch.category ? timelineCategoryZone(branch.category) : 'technical');
  }
  function timelineVisibleZoneLanes(branches) {
    const visible = branches.filter((branch) => (branch.status !== 'waiting' || timelineTestProjectEnabled) && !branch.collapsed);
    return {
      technical: new Set(visible.filter((branch) => timelineBranchZone(branch) === 'technical').map((branch) => branch.id)),
      auxiliary: new Set(visible.filter((branch) => timelineBranchZone(branch) === 'auxiliary').map((branch) => branch.id)),
    };
  }
  function timelineBranchStart(branch) {
    return branch.startedAt || branch.plannedStartAt || branch.events?.[0]?.at || '';
  }
  function timelineBranchStartOrder(left, right) {
    return timelineBranchStart(left).localeCompare(timelineBranchStart(right)) || left.lane - right.lane || String(left.id).localeCompare(String(right.id));
  }
  function timelineZoneStart(zone) {
    return zone === 'technical' ? 184 : 400 + Math.max(1, timelineZoneLanes.technical.size) * timelineLaneStep;
  }
  function timelineZoneWidth(zone) {
    return Math.max(timelineLaneStep, timelineZoneLanes[zone].size * timelineLaneStep);
  }
  function timelineHorizontalScroll(node) {
    const topScroll = node.querySelector('.timeline-scroll-top');
    const chartScroll = node.querySelector('.timeline-scroll');
    const chart = chartScroll.querySelector('.timeline-chart');
    const spacer = topScroll.firstElementChild;
    let pendingSyncTarget = null;
    let pendingSyncLeft = 0;
    let axisFrame = 0;
    const syncScroll = (source, target) => {
      if (pendingSyncTarget === source) {
        const isEcho = Math.abs(source.scrollLeft - pendingSyncLeft) < 0.5;
        pendingSyncTarget = null;
        if (isEcho) return;
      }
      if (Math.abs(target.scrollLeft - source.scrollLeft) < 0.5) return;
      pendingSyncTarget = target;
      pendingSyncLeft = source.scrollLeft;
      target.scrollLeft = pendingSyncLeft;
    };
    const syncFromTop = () => syncScroll(topScroll, chartScroll);
    const syncFromChart = () => syncScroll(chartScroll, topScroll);
    const keepAxisVisible = () => {
      if (axisFrame) return;
      axisFrame = requestAnimationFrame(() => {
        axisFrame = 0;
        chart.style.setProperty('--scroll-left', `${chartScroll.scrollLeft}px`);
      });
    };
    const updateWidth = () => {
      spacer.style.width = `${chart.scrollWidth}px`;
      keepAxisVisible();
    };
    const resizeObserver = new ResizeObserver(updateWidth);
    resizeObserver.observe(chart);
    resizeObserver.observe(chartScroll);
    topScroll.addEventListener('scroll', syncFromTop, { passive: true });
    chartScroll.addEventListener('scroll', syncFromChart, { passive: true });
    chartScroll.addEventListener('scroll', keepAxisVisible, { passive: true });
    keepAxisVisible();
    updateWidth();
    return {
      destroy() {
        resizeObserver.disconnect();
        cancelAnimationFrame(axisFrame);
        topScroll.removeEventListener('scroll', syncFromTop);
        chartScroll.removeEventListener('scroll', syncFromChart);
        chartScroll.removeEventListener('scroll', keepAxisVisible);
      },
    };
  }
  function portalToBody(node) {
    if (typeof document !== 'undefined') document.body.appendChild(node);
    return { destroy: () => node.remove() };
  }
  function openTimelineEventForm() {
    timelineEventFormError = '';
    timelineEventFormOpen = true;
  }
  function setDemoTimelineEventStatus(branchId, eventAt, status) {
    demoTimelineBranches = demoTimelineBranches.map((branch) => branch.id !== branchId ? branch : {
      ...branch,
      events: branch.events.map((event) => event.at === eventAt ? { ...event, status } : event),
    });
  }
  function endDemoBranch(branchId) {
    const branch = demoTimelineBranches.find((item) => item.id === branchId);
    if (!branch || branch.status !== 'active') return;
    const lastEventAt = Date.parse(branch.events.filter((event) => !event.planned).at(-1)?.at || branch.startedAt);
    const periodCap = timelineCycleMode === 'fixed' ? timelineEnd - 60 * 1000 : Number.POSITIVE_INFINITY;
    const endedAt = new Date(Math.min(lastEventAt + 30 * 60 * 1000, periodCap)).toISOString();
    const completedBranches = demoTimelineBranches.map((item) => {
      if (item.id === branchId) return { ...item, events: item.events.filter((event) => !event.planned), endedAt, status: 'completed' };
      return item;
    });
    demoTimelineBranches = completedBranches.map((item) => {
      if (item.status === 'waiting' && (item.dependsOn === branchId || item.dependencies?.some((dependency) => String(dependency.id) === String(branchId)))) {
        const unresolvedDependencies = item.dependencies?.filter((dependency) => dependency.type === 'FS' && completedBranches.find((candidate) => String(candidate.id) === String(dependency.id))?.status !== 'completed') || [];
        if (unresolvedDependencies.length) return { ...item, dependsOn: unresolvedDependencies[0].id };
        const nextStartedAt = new Date(Math.max(Date.parse(endedAt), Date.parse(item.plannedStartAt || endedAt))).toISOString();
        return {
          ...item,
          dependsOn: undefined,
          status: 'active',
          startedAt: nextStartedAt,
          events: [
            { at: nextStartedAt, title: translate('开始记录'), comment: translate('前置事件完成，连续任务已启动。'), status: 'smooth', startMarker: true },
          ],
        };
      }
      return item;
    });
  }
  function createDemoTimelineEvent() {
    const startedAt = timelineInputTimestamp(timelineEventStartedAt);
    const expectedEndAt = timelineInputTimestamp(timelineEventExpectedEndAt);
    if (!timelineEventTitle.trim() || !startedAt || !expectedEndAt || Date.parse(expectedEndAt) <= Date.parse(startedAt)) {
      timelineEventFormError = translate('预计结束时间需晚于开始时间。');
      return;
    }
    timelineSequence += 1;
    const id = timelineSequence;
    const title = timelineEventTitle.trim();
    let branch;
    if (timelineEventKind === 'continuous') {
      const parent = demoTimelineBranches.find((item) => String(item.id) === timelineEventParentId);
      if (!parent || parent.status === 'waiting') {
        timelineEventFormError = translate('请选择前置事件。');
        timelineSequence -= 1;
        return;
      }
      const plannedStartAt = startedAt;
      const activeStartAt = parent.status === 'completed'
        ? new Date(Math.max(Date.parse(parent.endedAt || plannedStartAt), Date.parse(plannedStartAt))).toISOString()
        : '';
      const side = 'right';
      const zone = timelineBranchZone(parent);
      branch = {
        id, side, zone, lane: timelineLane(zone), name: '你', initials: '你', color: 'custom', colorHex: timelineBranchColor(parent), title, customTitle: true, kind: 'continuous',
        status: activeStartAt ? 'active' : 'waiting', dependsOn: parent.id, plannedStartAt, startedAt: activeStartAt, expectedEndAt, endedAt: '', collapsed: false,
        events: activeStartAt ? [{ at: activeStartAt, title: translate('开始记录'), comment: translate('从这里记录这项工作的进展。'), status: 'smooth', startMarker: true }] : [],
      };
    } else {
      const side = 'right';
      const zone = 'technical';
      branch = {
        id, side, zone, lane: timelineLane(zone), name: '你', initials: '你', color: 'custom', colorHex: timelineEventColor, title, customTitle: true, kind: 'independent', status: 'active',
        startedAt, expectedEndAt, endedAt: '', collapsed: false,
        events: [{ at: startedAt, title: translate('开始记录'), comment: translate('从这里记录这项工作的进展。'), status: 'smooth', startMarker: true }],
      };
    }
    demoTimelineBranches = [...demoTimelineBranches, branch];
    timelineEventTitle = '';
    timelineEventFormOpen = false;
    timelineEventFormError = '';
  }
  function openTimelineManager() {
    selectTimelineManagedBranch(demoTimelineBranches.find((branch) => branch.status === 'active')?.id || '');
    timelineManageError = '';
    timelineManagerOpen = true;
  }
  function selectTimelineManagedBranch(branchId) {
    timelineManageBranchId = String(branchId);
    const firstEvent = demoTimelineBranches.find((branch) => String(branch.id) === timelineManageBranchId)?.events[0];
    timelineManageEventAt = firstEvent?.at || '';
    timelineManageStatus = firstEvent?.status || 'smooth';
  }
  function selectTimelineManagedStatusEvent(eventAt) {
    timelineManageEventAt = eventAt;
    const branch = demoTimelineBranches.find((item) => String(item.id) === timelineManageBranchId);
    timelineManageStatus = branch?.events.find((event) => event.at === eventAt)?.status || 'smooth';
  }
  function updateManagedEventStatus() {
    const branch = demoTimelineBranches.find((item) => String(item.id) === timelineManageBranchId);
    if (!branch || !timelineManageEventAt) {
      timelineManageError = translate('请选择要更新状态的事件卡片。');
      return;
    }
    setDemoTimelineEventStatus(branch.id, timelineManageEventAt, timelineManageStatus);
    timelineManagerOpen = false;
    timelineManageError = '';
  }
  function addManagedProgress() {
    const branch = demoTimelineBranches.find((item) => String(item.id) === timelineManageBranchId);
    const at = timelineInputTimestamp(timelineProgressAt);
    if (!branch || branch.status !== 'active' || !timelineProgressTitle.trim() || !at) {
      timelineManageError = translate('请选择进行中的事件并填写进展名称。');
      return;
    }
    demoTimelineBranches = demoTimelineBranches.map((item) => item.id !== branch.id ? item : {
      ...item,
      events: [...item.events, { at, title: timelineProgressTitle.trim(), comment: timelineProgressComment.trim(), custom: true, status: 'smooth' }].sort((left, right) => Date.parse(left.at) - Date.parse(right.at)),
    });
    timelineProgressTitle = '';
    timelineProgressComment = '';
    timelineManagerOpen = false;
    timelineManageError = '';
  }
  function addManagedForecast() {
    const branch = demoTimelineBranches.find((item) => String(item.id) === timelineManageBranchId);
    const at = timelineInputTimestamp(timelineProgressAt);
    if (!branch || branch.status !== 'active' || !timelineProgressTitle.trim() || !at) {
      timelineManageError = translate('请选择进行中的事件并填写进展名称。');
      return;
    }
    demoTimelineBranches = demoTimelineBranches.map((item) => item.id !== branch.id ? item : {
      ...item,
      expectedEndAt: timelineProgressCompletes ? at : item.expectedEndAt,
      events: [
        ...item.events.map((entry) => timelineProgressCompletes && entry.planned ? { ...entry, completion: false } : entry),
        { at, title: timelineProgressTitle.trim(), comment: timelineProgressComment.trim(), custom: true, planned: true, status: 'smooth', completion: timelineProgressCompletes },
      ].sort((left, right) => Date.parse(left.at) - Date.parse(right.at)),
    });
    timelineProgressTitle = '';
    timelineProgressComment = '';
    timelineProgressCompletes = false;
    timelineManagerOpen = false;
    timelineManageError = '';
  }
  function completeManagedEvent() {
    const branch = demoTimelineBranches.find((item) => String(item.id) === timelineManageBranchId);
    if (!branch || branch.status !== 'active') {
      timelineManageError = translate('请选择进行中的事件。');
      return;
    }
    endDemoBranch(branch.id);
    timelineManagerOpen = false;
    timelineManageError = '';
  }
  $: projectInfo = projectVersionSnapshot || data || {};
  $: relationshipMembers = (data?.members || []).filter((member) => !data?.ownerId || member.id !== data.ownerId);
  $: projectVersionOptions = projectVersions.map((version) => ({
    value: String(version.version),
    label: `${$t('版本')} ${version.version}${version.created ? ` · ${formatDate(version.created)}` : ''} · ${$t('修改者')}：${version.editorName || $t('未填写')}`,
  }));
  onMount(async () => {
    if (pathname === '/') {
      try {
        const response = await fetch('/api/hpahub/home', { cache: 'no-store', headers: token ? { Authorization: `Bearer ${token}` } : {} });
        if (response.ok) home = await response.json();
      } catch { /* 热门栏非关键路径，失败时仅展示 hero */ }
      loading = false;
      return;
    }
    if (!['community', 'showcase'].includes(section)) { loading = false; return; }
    if (section === 'community' && !id) {
      data = { items: [] };
      await loadMoreMembers();
      return;
    }
    if (section === 'showcase' && !id) {
      data = { items: [] };
      await loadMoreProjects();
      return;
    }
    try {
      const endpoint = section === 'community' ? 'members' : 'projects';
      const response = await fetch(`/api/hpahub/${endpoint}${id ? '/' + encodeURIComponent(id) : ''}`, {
        cache: 'no-store',
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      });
      if (!response.ok) { error = response.status === 404 ? '内容不存在或未公开。' : '加载失败（{status}）'; errorParams = { status: response.status }; return; }
      data = await response.json();
      if (section === 'showcase' && id) {
        await loadPublicProjectVersions();
        if (token) {
          await loadManagement();
        }
        if (data.canApply && token) {
          try {
            const response = await fetch('/api/hpahub/me/center', { cache: 'no-store', headers: { Authorization: `Bearer ${token}` } });
            if (!response.ok) throw new Error();
            identityOptions = (await response.json()).identityOptions || [];
          } catch { applyError = '身份列表加载失败，请刷新页面重试。'; }
        }
      }
      if (section === 'community' && id) {
        const candidates = [
          ['completed', data.projectsCompleted?.length || 0],
          ['ongoing', data.projectsOngoing?.length || 0],
          ['career', data.career?.length || 0],
          ['skills', data.skills?.length || 0],
        ];
        activeTab = candidates.find(([, count]) => count > 0)?.[0] || 'completed';
      }
    } catch (e) { error = e.message; } finally { loading = false; }
  });
  async function loadMoreProjects() {
    if (projectPageLoading || (projectOffset > 0 && !projectHasMore)) return;
    projectPageLoading = true;
    projectPageError = '';
    try {
      const response = await fetch(`/api/hpahub/projects?offset=${projectOffset}`, {
        cache: 'no-store',
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      });
      if (!response.ok) throw new Error(translate('加载失败（{status}）', { status: response.status }));
      const page = await response.json();
      data = { ...data, items: [...(data?.items || []), ...page.items] };
      projectOffset = page.nextOffset;
      projectHasMore = page.hasMore;
    } catch (e) {
      projectPageError = e.message;
    } finally {
      projectPageLoading = false;
      loading = false;
    }
  }

  async function loadMoreMembers() {
    if (memberLoading || (memberOffset > 0 && !memberHasMore)) return;
    memberLoading = true;
    try {
      const response = await fetch(`/api/hpahub/members?offset=${memberOffset}`, { cache: 'no-store', headers: token ? { Authorization: `Bearer ${token}` } : {} });
      if (!response.ok) throw new Error(translate('加载失败（{status}）', { status: response.status }));
      const page = await response.json();
      data = { ...data, items: [...(data?.items || []), ...page.items] };
      memberOffset = page.nextOffset;
      memberHasMore = page.hasMore;
    } catch (e) { error = e.message; } finally { memberLoading = false; loading = false; }
  }

  async function loadPublicProjectVersions() {
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/versions`, {
        cache: 'no-store',
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      });
      if (!response.ok) throw new Error();
      const result = await response.json();
      projectVersions = result.items || [];
      latestProjectVersion = Number(result.currentVersion || data?.version || 1);
      selectedProjectVersion = String(latestProjectVersion);
      selectedProjectVersionEditor = projectVersions.find((version) => Number(version.version) === latestProjectVersion)?.editorName || '';
    } catch {
      projectVersionError = '版本记录加载失败，请刷新页面重试。';
    }
  }

  async function selectPublicProjectVersion(event) {
    const version = Number(event.detail);
    if (!Number.isInteger(version) || version < 1) return;
    selectedProjectVersion = String(version);
    selectedProjectVersionEditor = projectVersions.find((item) => Number(item.version) === version)?.editorName || '';
    projectVersionSnapshot = null;
    projectVersionError = '';
    if (version === latestProjectVersion) return;
    projectVersionLoading = true;
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/versions/${version}`, {
        cache: 'no-store',
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      });
      if (!response.ok) throw new Error();
      const result = await response.json();
      projectVersionSnapshot = result.snapshot || {};
      selectedProjectVersionEditor = result.editorName || selectedProjectVersionEditor;
    } catch {
      projectVersionError = '版本记录加载失败，请刷新页面重试。';
    } finally {
      projectVersionLoading = false;
    }
  }
  $: items = Array.isArray(data) ? data : data?.items || [];
  // shortcut: 演示卡片在 /api/hpahub/home 无数据时展示版式，真实内容稳定后删除
  const demoProjects = [
    { id: '', title: '智能家居中控系统', ownerName: '示例工程师', ownerAvatarUrl: '', followCount: 12, updated: '', difficulty: 'S', adventureStyle: 'project' },
    { id: '', title: '开源键盘固件', ownerName: '示例工程师', ownerAvatarUrl: '', followCount: 8, updated: '', difficulty: 'A', adventureStyle: 'dungeon' },
    { id: '', title: '桌面灯带控制器', ownerName: '示例工程师', ownerAvatarUrl: '', followCount: 5, updated: '', difficulty: 'B', adventureStyle: 'boss' },
    { id: '', title: '桌面电源管理器', ownerName: '示例工程师', ownerAvatarUrl: '', followCount: 3, updated: '', difficulty: 'C', adventureStyle: 'project' },
  ];
  const demoEngineers = [
    { id: '', name: '示例工程师 A', avatarUrl: '', identities: [{ name: '电子工程师' }], admireCount: 24 },
    { id: '', name: '示例工程师 B', avatarUrl: '', identities: [{ name: '机械设计师' }], admireCount: 12 },
    { id: '', name: '示例工程师 C', avatarUrl: '', identities: [{ name: '固件工程师' }], admireCount: 6 },
  ];
  $: shownProjects = home?.popularProjects?.length ? home.popularProjects : demoProjects;
  $: shownEngineers = home?.popularEngineers?.length ? home.popularEngineers : demoEngineers;
  $: featuredSkills = (data?.skills || []).filter((skill) => skill.featured);
  $: shownSkills = featuredSkills.length ? featuredSkills : (data?.skills || []);
  const statusLabels = { not_started: '未开始', ongoing: '已启动', long_term: '长期项目', paused: '暂停中', terminated: '已中止', completed: '已完成' };
  const hallStatuses = ['not_started', 'ongoing', 'long_term', 'paused', 'completed', 'terminated'];
  const natureLabels = { commercial: '商业盈利', learning: '学习交流', showcase: '技术展示', research: '科学研究' };
  let hallQuery = '';
  let hallSort = 'latest';
  let hallStatus = '';
  let hallNature = '';
  $: hallQueryText = hallQuery.trim().toLowerCase();
  $: hallProjects = [...items]
    .filter((project) => {
      if (hallStatus && project.status !== hallStatus) return false;
      if (hallNature && project.projectNature !== hallNature) return false;
      if (!hallQueryText) return true;
      return [project.title, project.creatorName, project.ownerName].some((value) => String(value || '').toLowerCase().includes(hallQueryText));
    })
    .sort((a, b) => {
      if (hallSort === 'hot') return (b.followCount || 0) - (a.followCount || 0) || (b.participantCount || 0) - (a.participantCount || 0);
      if (hallSort === 'difficulty') return difficultyRank(b.difficulty) - difficultyRank(a.difficulty) || (b.followCount || 0) - (a.followCount || 0);
      if (hallSort === 'participants') return (b.participantCount || 0) - (a.participantCount || 0);
      return new Date(b.publishedAt || 0) - new Date(a.publishedAt || 0);
    });
  const currentStatusLabels = { busy: '忙碌', free: '空闲' };
  const genderLabels = { male: '男', female: '女', nonbinary: '非二元' };
  const relationLabels = { admire: '关注', watch: '监视', investigate: '调查' };
  const recognizedLabels = { 1: '有点东西', 2: '他不对劲', 3: '他真会啊', 4: '他太强了！', 5: '他是超人！' };
  const relationOptions = Object.entries(relationLabels);
  function statusLabel(status) { return $t(statusLabels[status] || status); }
  function formatDate(value) {
    if (!value) return '';
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? '' : date.toLocaleDateString($locale);
  }
  function relativeUpdateTime(value) {
    const updatedAt = new Date(value || '').getTime();
    if (!Number.isFinite(updatedAt)) return '';
    const minutes = Math.max(0, Math.floor((Date.now() - updatedAt) / 60000));
    if (minutes === 0) return translate('刚刚');
    if (minutes < 60) return translate('{count} 分钟前', { count: minutes });
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return translate('{count} 小时前', { count: hours });
    return translate('{count} 天前', { count: Math.floor(hours / 24) });
  }
  function careerProgress(badge) {
    const span = badge.nextLevelXp - badge.levelMinXp;
    if (!span || span <= 0) return 100;
    return Math.max(0, Math.min(100, Math.round(((badge.totalXp - badge.levelMinXp) / span) * 100)));
  }
  function medalLevel(level) {
    return Math.floor((level || 0) / 10) * 10;
  }
  async function endorseSkill(skill) {
    if (!token) return;
    skillError = '';
    try {
      const response = await fetch(`/api/hpahub/skills/${encodeURIComponent(skill.userSkillId)}/like`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}` },
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error('点赞失败，请重试。');
      data = {
        ...data,
        skills: data.skills.map((item) => item.userSkillId === skill.userSkillId
          ? { ...item, likedByMe: result.liked, likeCount: result.likeCount, likeTier: result.likeTier }
          : item),
      };
    } catch (err) {
      skillError = err.message || '点赞失败，请重试。';
    }
  }

  async function loadManagement() {
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/management`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (response.ok) management = await response.json();
    } catch { managementError = '加载管理信息失败'; }
  }
  async function submitCompletionRequest() {
    if (!completionMessage.trim() || completionBusy) return;
    completionBusy = true; completionError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/completions`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ message: completionMessage }) });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '提交完成申请失败');
      data = { ...data, viewerCompletionPending: true, canRequestCompletion: false };
      completionMessage = '';
    } catch (err) { completionError = err.message || '提交完成申请失败'; }
    finally { completionBusy = false; }
  }
  async function updateManagement(path, body) {
    managementBusy = true; managementError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/${path}`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
      if (!response.ok) { const result = await response.json().catch(() => ({})); throw new Error(result.message || '操作失败'); }
      const result = await response.json().catch(() => null);
      if (path.includes('/owner-response') && result) {
        data = { ...data, departureRequest: result };
        if (result.status === 'approved') { window.location.reload(); return; }
      }
      if (path.endsWith('/roles') && result) {
        const memberId = decodeURIComponent(path.split('/')[1]);
        management = { ...management, members: management.members.map((member) => member.id === memberId ? { ...member, ...result } : member) };
        data = { ...data, members: data.members.map((member) => member.id === memberId ? { ...member, ...result } : member) };
      }
      await loadManagement();
    } catch (err) { managementError = err.message || '操作失败'; }
    finally { managementBusy = false; }
  }

  async function awardProjectTitle(member) {
    managementBusy = true; managementError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/titles`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ userId: member.id }) });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '授予头衔失败');
      await loadManagement();
    } catch (err) { managementError = err.message || '授予头衔失败'; }
    finally { managementBusy = false; }
  }

  async function submitLeaveRequest() {
    if (!leaveReason.trim() || leaveBusy) return;
    leaveBusy = true; leaveError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/leave-requests`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ reason: leaveReason }) });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '申请退出失败');
      data = { ...data, canRequestLeave: false, departureRequest: result };
      leaveReason = '';
    } catch (err) { leaveError = err.message || '申请退出失败'; }
    finally { leaveBusy = false; }
  }

  async function respondToRemoval(decision) {
    if (!data?.removalRequest || managementBusy) return;
    managementBusy = true; managementError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/departure-requests/${encodeURIComponent(data.removalRequest.id)}/member-response`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ decision }) });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '回应失败');
      if (result.status === 'approved') { window.location.reload(); return; }
      data = { ...data, removalRequest: result, alreadyMember: result.status !== 'approved' };
      await loadManagement();
    } catch (err) { managementError = err.message || '回应失败'; }
    finally { managementBusy = false; }
  }

  async function submitRemovalRequest(member) {
    if (!removalReason.trim() || managementBusy) return;
    managementBusy = true; managementError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(id)}/members/${encodeURIComponent(member.id)}/removal-requests`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ reason: removalReason }) });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '请离申请提交失败');
      removalReason = ''; removalTarget = '';
      await loadManagement();
    } catch (err) { managementError = err.message || '请离申请提交失败'; }
    finally { managementBusy = false; }
  }

  async function applyToProject() {
    if (!token || !data?.canApply) return;
    applying = true;
    applyError = '';
    applyNotice = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(data.id)}/apply`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({
          message: applyMessage,
          profession: applyProfession,
          time: applyTime,
          ability: applyAbility,
          acceptedTerms: acceptTerms ? data.confidentialityTerms : '',
        }),
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '申请失败，请重试。');
      data = { ...data, canApply: false, applicationPending: !result.autoAccepted, alreadyMember: result.autoAccepted };
      applyNotice = result.autoAccepted ? '已自动加入项目！' : '申请已提交，等待管理员审批。';
    } catch (err) {
      applyError = err.message || '申请失败，请重试。';
    } finally {
      applying = false;
    }
  }

  async function toggleFollow() {
    if (!token || !data?.canFollow) return;
    followBusy = true;
    followError = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(data.id)}/follow`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}` },
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '关注失败，请重试。');
      data = { ...data, following: result.following };
    } catch (err) {
      followError = err.message || '关注失败，请重试。';
    } finally {
      followBusy = false;
    }
  }

  async function requestImprovement() {
    if (!token || !data?.canRequestImprovement) return;
    improving = true;
    improvementError = '';
    improvementNotice = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(data.id)}/improvement`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ message: improvementMessage, acceptedTerms: acceptTerms ? data.confidentialityTerms : '' }),
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '改进申请失败，请重试。');
      data = { ...data, canRequestImprovement: false, improvementPending: true };
      improvementNotice = '改进申请已提交，等待管理员审批。';
    } catch (err) {
      improvementError = err.message || '改进申请失败，请重试。';
    } finally {
      improving = false;
    }
  }

  async function setRelation(type) {
    if (!token || !data?.relations?.canRelate) return;
    relationBusy = type;
    relationError = '';
    try {
      const next = data.relations.myRelation === type ? 'none' : type;
      const response = await fetch(`/api/hpahub/members/${encodeURIComponent(data.id)}/relation`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ relation: next }),
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '保存关系失败，请重试。');
      data = { ...data, relations: result };
    } catch (err) {
      relationError = err.message || '保存关系失败，请重试。';
    } finally {
      relationBusy = '';
    }
  }
</script>

<main class="dashboard public-page">
  {#if pathname === '/'}
    <section class="public-hero">
      <div class="hero-orb" aria-hidden="true"><span></span><span></span></div>
      <div class="hero-badge" aria-hidden="true"><i></i> HPA · TELEMETRY &amp; LAB</div>
      <h1>{$t('硬件保护协会')}</h1>
      <p class="hero-en">Hardware Protection Association</p>
      <p class="hero-motto">{$t('创造，保护，调查')}</p>
      <p class="hero-disclaimer"><span class="disclaimer-mark" aria-hidden="true">※</span>{$t('本网站所有内容纯属娱乐，世界上不存在硬件保护协会或任何相关组织。')}<span class="disclaimer-sign" aria-hidden="true"><span class="disclaimer-corrupt">[ERR 0x5F] UTF8_DECODE_FAILED: å…¬ä¼—èµ„è®¯åº”å¯¹åŠžå…¬å®¤</span><span class="disclaimer-tag">// {$t('数据已隐藏')}</span></span></p>
      <p class="hero-actions"><a href="/showcase">{$t('项目大厅')}</a><a href="/brief">{$t('协会简介')}</a><a href="/rules">{$t('协会会规')}</a></p>
    </section>
    <section class="home-shelf">
      <div class="shelf-head"><h2>{$t('热门项目')}</h2><a href="/showcase">{$t('项目大厅')} →</a></div>
      <div class="home-grid">
        {#each shownProjects as project (project.id || project.title)}
          <a class="yt-card" href={project.id ? '/showcase/' + encodeURIComponent(project.id) : '/showcase'}>
            <span class={`yt-thumb yt-${project.adventureStyle}`}>{#if project.difficulty}<span class="yt-badge project-grade-tag">{$t('级别：')}<span class={`rank rank-text project-grade rank-${difficultyRank(project.difficulty)}`}>{project.difficulty}</span></span>{:else}<span class="yt-badge rank-pending">{$t('级别：{level}', { level: $t('待定') })}</span>{/if}</span>
            <div class="yt-body">
              {#if project.ownerAvatarUrl}<img class="yt-avatar" src={project.ownerAvatarUrl} alt="" loading="lazy" />{:else}<span class="yt-avatar" aria-hidden="true"></span>{/if}
              <div>
                <h3>{project.title}</h3>
                {#if project.projectNumber}<small class="project-number">{project.projectNumber}</small>{/if}
                <p class="yt-meta"><RedactedText text={project.ownerName || '—'} hidden={!!project.ownerRedacted} /></p>
                <p class="yt-meta">{$t('关注')} {project.followCount}{#if project.updated} · {formatDate(project.updated)}{/if}</p>
              </div>
            </div>
          </a>
        {/each}
      </div>
    </section>
    <section class="home-shelf">
      <div class="shelf-head"><h2>{$t('热门工程师')}</h2><a href="/community">{$t('成员')} →</a></div>
      <div class="home-grid engineer-grid">
        {#each shownEngineers as engineer (engineer.id || engineer.name)}
          <a class="engineer-card" href={engineer.id ? '/community/' + encodeURIComponent(engineer.id) : '/community'}>
            {#if engineer.avatarUrl}<img class="engineer-avatar" src={engineer.avatarUrl} alt="" loading="lazy" />{:else}<span class="engineer-avatar" aria-hidden="true"></span>{/if}
            <h3>{engineer.name}</h3>
            <p class="yt-meta">{#if engineer.identities.length}{#each engineer.identities as identity, i}{#if i} · {/if}<RedactedText text={identity.name} hidden={!!identity.redacted} />{/each} · {/if}{$t('关注')} {engineer.admireCount}</p>
          </a>
        {/each}
      </div>
    </section>
  {:else if section === 'brief' || section === 'brief.html'}
    <article class="prose"><h1>{$t('组织简介')}</h1><p>{$t('待定')}</p></article>
  {:else if section === 'rules' || section === 'rules.html'}
    <article class="prose"><h1>{$t('协会会规')}</h1><p>{$t('敬请期待！')}</p></article>
  {:else if loading}<p role="status">{$t('正在加载…')}</p>
  {:else if error}<p class="message error" role="alert">{$t(error, errorParams)}</p>
  {:else if section === 'community'}
    {#if id}
      <a class="member-profile-back" href="/community">{$t('返回成员列表')}</a>
      <header class="profile-heading member-profile-heading">
        {#if data.avatarRedacted}<span class="avatar redacted-avatar" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{:else if data.avatarUrl}<img class="avatar" src={data.avatarUrl} alt="" />{:else}<span class="avatar avatar-default" aria-hidden="true"></span>{/if}
        <div class="member-profile-copy">
          {#if (data.earnedTitles || data.officialTitles || []).length}<div class="member-name-titles" aria-label={$t('头衔')}>{#each data.earnedTitles || data.officialTitles || [] as title}<span class={`member-name-title rank rank-text rank-${title.isOfficial ? 5 : 4}`}>{title.name}</span>{/each}</div>{/if}
          <h1>{data.name}</h1>
          {#if data.identityCode}<small class="identity-code">{data.identityCode}</small>{/if}
            <div class="profile-badges" aria-label={$t('个人资料')}>
              {#if data.currentStatus}<span class={`profile-badge status-badge status-${data.statusRedacted ? 'redacted' : data.currentStatus}`}>{$t('当前状态')} · <RedactedText text={$t(currentStatusLabels[data.currentStatus] || data.currentStatus)} hidden={!!data.statusRedacted} /></span>{/if}
              {#if data.gender}<span class={`profile-badge gender-badge gender-${data.gender}`}>{$t('性别')} · {$t(genderLabels[data.gender] || data.gender)}</span>{/if}
              {#if data.identities?.length}
                {#each data.identities as identity}
                  <span class={`profile-badge role-badge role-${identity.category === 'main' ? 'main' : 'support'}`}>
                    {#if identity.redacted}<RedactedText text={identity.name} hidden={true} />{:else}{$t(identity.category === 'main' ? '主力职业' : '辅助职业')} · {identity.name}{/if}
                  </span>
                {/each}
              {:else}<span class="profile-badge role-badge">{$t('职业')} · {$t('未填写')}</span>{/if}
            </div>
        </div>
      </header>
      {#if data.relations}
        <div class="relation-panel">
          <div class="relation-counts">
            <span>{$t('被关注')} <strong>{data.relations.admireCount}</strong></span>
            <span>{$t('被监视')} <strong>{data.relations.watchCount}</strong></span>
            <span>{$t('被调查')} <strong>{data.relations.investigateCount}</strong></span>
          </div>
          {#if data.relations.canRelate}
            <div class="relation-actions">
              {#each relationOptions as [type, label]}
                <button type="button" class:active={data.relations.myRelation === type} on:click={() => setRelation(type)} disabled={relationBusy === type}>{$t(label)}</button>
              {/each}
            </div>
          {/if}
          {#if data.relations.myRelation}<p class="relation-current">{$t('你正在{relation}此人', { relation: $t(relationLabels[data.relations.myRelation]) })}</p>{/if}
          {#if relationError}<p class="relation-error">{$t(relationError)}</p>{/if}
          {#if !token}<p class="relation-hint">{$t('登录后可设置互动关系。')}</p>{/if}
        </div>
      {/if}
      {#if data.cards?.length}<div class="public-grid">{#each data.cards as card}<article class="public-card">{#if !card.redacted && card.identityCode}<small class="identity-code">{card.identityCode}</small>{/if}<h2><RedactedText text={card.title} hidden={!!card.redacted} /></h2>{#if card.redacted}<p><RedactedText text={card.text} hidden={true} /></p>{:else if card.layout?.version === 1}<CardCanvas layout={card.layout} images={card.imageUrls || []} />{:else}<MarkdownContent text={card.text} />{/if}{#if card.redacted || card.layout?.version !== 1}<div class="image-grid">{#if card.redacted}{#each Array(card.imageCount || 0) as _}<span class="redacted-image" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{/each}{/if}{#each card.imageUrls || [] as url}<a href={url} target="_blank" rel="noreferrer"><img src={url} alt={card.title} loading="lazy" /></a>{/each}</div>{/if}</article>{/each}</div>{:else}<p>{$t('暂无公开卡片。')}</p>{/if}
      <nav class="profile-tabs" aria-label={$t('公开资料')}>
        <button type="button" class:active={activeTab === 'completed'} on:click={() => activeTab = 'completed'}>{$t('完成项目')}<span>{data.projectsCompleted?.length || 0}</span></button>
        <button type="button" class:active={activeTab === 'ongoing'} on:click={() => activeTab = 'ongoing'}>{$t('进行中项目')}<span>{data.projectsOngoing?.length || 0}</span></button>
        <button type="button" class:active={activeTab === 'career'} on:click={() => activeTab = 'career'}>{$t('职业等级')}<span>{data.career?.length || 0}</span></button>
        <button type="button" class:active={activeTab === 'skills'} on:click={() => activeTab = 'skills'}>{$t('技能展示')}<span>{shownSkills.length}</span></button>
      </nav>
      {#if activeTab === 'completed'}
        {#if data.projectsCompleted?.length}
          <div class="public-grid">
            {#each data.projectsCompleted as project}
              <article class="public-card project-card">
                {#if project.redacted}<h2><RedactedText text={project.title} hidden={true} /></h2>{:else}
                <div class="project-meta"><span class="project-status done">{$t('已完成')}</span>{#if project.completionNumber}<span>{$t('第 {number} 次', { number: project.completionNumber })}</span>{/if}{#if project.difficulty}<span class="project-grade-tag">{$t('项目级别')}<span class={`rank rank-text project-grade rank-${difficultyRank(project.difficulty)}`}>{project.difficulty}</span></span>{:else}<span class="rank-pending">{$t('项目级别')} {$t('待定')}</span>{/if}</div>
                <h2><a href={'/showcase/' + encodeURIComponent(project.id)}>{project.title}</a></h2>
                {#if project.projectNumber}<small class="project-number">{project.projectNumber}</small>{/if}
                <p class="project-owner">{#if project.ownerAvatarUrl}<img class="owner-avatar" src={project.ownerAvatarUrl} alt="" loading="lazy" />{:else}<span class="owner-avatar" aria-hidden="true"></span>{/if}{$t('负责人')}：<RedactedText text={project.ownerName || '—'} hidden={!!project.ownerRedacted} />{#if project.updated} · {$t('更新于')} {formatDate(project.updated)}{/if}</p>{/if}
              </article>
            {/each}
          </div>
        {:else}
          <p class="tab-empty">{$t('暂无完成项目。')}</p>
        {/if}
      {:else if activeTab === 'ongoing'}
        {#if data.projectsOngoing?.length}
          <div class="public-grid">
            {#each data.projectsOngoing as project}
              <article class="public-card project-card">
                {#if project.redacted}<h2><RedactedText text={project.title} hidden={true} /></h2>{:else}
                <div class="project-meta"><span class="project-status">{$t('进行中')}</span>{#if project.difficulty}<span class="project-grade-tag">{$t('项目级别')}<span class={`rank rank-text project-grade rank-${difficultyRank(project.difficulty)}`}>{project.difficulty}</span></span>{:else}<span class="rank-pending">{$t('项目级别')} {$t('待定')}</span>{/if}</div>
                <h2><a href={'/showcase/' + encodeURIComponent(project.id)}>{project.title}</a></h2>
                {#if project.projectNumber}<small class="project-number">{project.projectNumber}</small>{/if}
                <p class="project-owner">{#if project.ownerAvatarUrl}<img class="owner-avatar" src={project.ownerAvatarUrl} alt="" loading="lazy" />{:else}<span class="owner-avatar" aria-hidden="true"></span>{/if}{$t('负责人')}：<RedactedText text={project.ownerName || '—'} hidden={!!project.ownerRedacted} />{#if project.updated} · {$t('更新于')} {formatDate(project.updated)}{/if}</p>{/if}
              </article>
            {/each}
          </div>
        {:else}
          <p class="tab-empty">{$t('暂无进行中项目。')}</p>
        {/if}
      {:else if activeTab === 'career'}
        {#if data.career?.length}
          <div class="career-grid">
            {#each data.career as badge}
              <article class="career-card">
                {#if badge.redacted}<h3><RedactedText text={badge.careerName} hidden={true} /></h3><RedactedText text={badge.levelTitle} hidden={true} />{:else}
                <div class="career-head"><h3>{badge.careerName}</h3><span class={`rank rank-text rank-${levelRank(badge.level)}`}>{badge.levelTitle || `Lv.${badge.level}`}</span></div>
                <p>{badge.totalXp} XP · {$t('最高等级')} Lv.{badge.maxLevel}</p>
                <div class="progress" role="img" aria-label={`${badge.totalXp} / ${badge.nextLevelXp} XP`}><span style={`width:${careerProgress(badge)}%`}></span></div>
                {#if badge.nextLevelXp}<small>{$t('下一等级')} {badge.nextLevelTitle} · {badge.nextLevelXp} XP</small>{:else}<small>{$t('已达到当前最高等级')}</small>{/if}
                {#if medalLevel(badge.level) >= 10}
                  <div class="milestones" aria-label={$t('徽章占位')}>
                    <span class={`rank rank-disc rank-${levelRank(badge.level)}`} title={`Lv.${badge.level} ${$t('徽章占位')}`}><span class="flash-layer" aria-hidden="true"></span>{medalLevel(badge.level)}</span>
                  </div>
                {/if}
                {/if}
              </article>
            {/each}
          </div>
        {:else}
          <p class="tab-empty">{$t('暂无职业等级。')}</p>
        {/if}
      {:else if activeTab === 'skills'}
        {#if skillError}<p class="message error" role="alert">{$t(skillError)}</p>{/if}
        {#if shownSkills.length}
          <ul class="public-skill-list">
            {#each shownSkills as skill}
              <li class="public-skill">
                {#if skill.redacted}<strong><RedactedText text={skill.name} hidden={true} /></strong><p><RedactedText text={skill.abilityNote} hidden={true} /></p><p><RedactedText text={skill.proficiency} hidden={true} /></p><div class="image-grid">{#each Array(skill.imageCount || 0) as _}<span class="redacted-image" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{/each}</div>{#each skill.links || [] as link}<p><RedactedText text={link} hidden={true} /></p>{/each}{:else}
                <div class="public-skill-head"><strong>{skill.name}</strong>{#if skill.proficiency}<span class="meta">{$t('熟练程度')}：{$t(skill.proficiency)}</span>{/if}</div>
                {#if skill.abilityNote}<p>{skill.abilityNote}</p>{/if}
                {#if skill.images?.length}
                  <div class="public-skill-images">
                    {#each skill.images as url}
                      <a href={url} target="_blank" rel="noreferrer"><img src={url} alt={skill.name} loading="lazy" /></a>
                    {/each}
                  </div>
                {/if}
                {#if skill.links?.length}
                  <ul class="public-skill-links">
                    {#each skill.links as link}
                      <li><a href={link} target="_blank" rel="noreferrer">{link}</a></li>
                    {/each}
                  </ul>
                {/if}
                <div class="public-skill-foot">
                  {#if skill.canEndorse}
                    <button type="button" class:liked={skill.likedByMe} class="like-button" on:click={() => endorseSkill(skill)} aria-pressed={skill.likedByMe} aria-label={$t(skill.likedByMe ? '取消认可' : '认可')}>
                      <svg class="thumb" viewBox="0 0 24 24" width="14" height="14" fill={skill.likedByMe ? 'currentColor' : 'none'} stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                        <path d="M7 10v12" />
                        <path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z" />
                      </svg>
                      <span>{skill.likedByMe ? $t('你已认可') : $t('认可')}</span>
                      <span class="like-sep" aria-hidden="true">·</span>
                      <span class="like-number">{skill.likeCount}</span>
                    </button>
                  {:else}
                    <span class="like-count"><svg class="thumb" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7 10v12" /><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z" /></svg> {skill.likeCount}</span>
                  {/if}
                  {#if skill.likeTier > 0}<span class={`recognized rank rank-pill rank-${skill.likeTier}`}><span class="flash-layer" aria-hidden="true"></span>{$t(recognizedLabels[skill.likeTier])}</span>{/if}
                  {#if !token}<span class="meta">{$t('登录后可点赞')}</span>{/if}
                </div>{/if}
              </li>
            {/each}
          </ul>
        {:else}
          <p class="tab-empty">{$t('暂无技能展示。')}</p>
        {/if}
      {/if}
    {:else}
      <h1>{$t('成员')}</h1><p>{$t('认识 HPA 的成员。')}</p>
      {#if items.length}
        <div class="public-grid">
          {#each items as member}
            <a class="public-card member-card member-card-link" href={member.id ? '/community/' + encodeURIComponent(member.id) : undefined}>
              <div class="member-card-head">
                {#if member.avatarUrl}<img class="avatar" src={member.avatarUrl} alt="" />{:else}<span class="avatar avatar-default" aria-hidden="true"></span>{/if}
                <h2>{member.name}</h2>
              </div>
              <div class="member-card-details">
                <span class="member-card-item">{$t('职业')} · {member.smallCard?.profession || $t('未填写')}</span>
                {#if member.smallCard?.title}<span class="member-card-item">{$t('头衔')} · {member.smallCard.title}{#if member.smallCard.titleIssuer} · {$t('授予者')}：{member.smallCard.titleIssuer}{/if}</span>{/if}
                <span class="member-card-item">{$t('技能')} · {member.smallCard?.skill || $t('未填写')}</span>
                <div class="member-card-ratings">
                  <span class="member-card-label">{$t('获得评分')}</span>
                  <div class="member-card-rating-list" aria-label={$t('获得评分')}>
                    {#if member.smallCard?.ratings?.length}
                      {#each member.smallCard.ratings as rating}<span class="project-grade-tag"><span class={`rank rank-text project-grade rank-${difficultyRank(rating.grade)}`}>{rating.grade}</span>{rating.count}</span>{/each}
                    {:else}
                      <span class="member-card-item member-card-empty">{$t('暂未获得')}</span>
                    {/if}
                  </div>
                </div>
              </div>
            </a>
          {/each}
        </div>
      {:else}<p>{$t('暂无成员。')}</p>{/if}
      {#if memberHasMore}<InfiniteScroll hasMore={memberHasMore} loading={memberLoading} error={error} on:load={loadMoreMembers} />{/if}
    {/if}
  {:else if section === 'showcase'}
    {#if id && pageAction === 'apply'}
      {#if data}
        <main class="dashboard project-apply-page">
          <a href={'/showcase/' + encodeURIComponent(data.id)}>{$t('返回项目详情')}</a>
          <header class="page-heading"><div><h1>{$t(data.joinMode === 'open' ? '加入项目' : '申请加入')}</h1><p>{data.title}</p></div></header>
          {#if !token}
            <section class="project-apply"><p>{$t('登录后可加入或申请加入此项目。')}</p><a class="primary" href="/sign-in">{$t('登录')}</a></section>
          {:else if data.canApply}
            <section class="project-apply" aria-labelledby="project-apply-title">
              <h2 id="project-apply-title">{$t(data.joinMode === 'open' ? '加入项目' : '申请加入')}</h2>
              <p>{data.joinMode === 'open' ? $t('此项目允许自由加入，填写身份和帮助后即可成为成员。') : $t('此项目需要申请，填写身份和帮助后等待审批。')}</p>
              <label>{$t('参与身份')}<select bind:value={applyProfession}><option value="">{$t('请选择身份')}</option>{#each identityOptions as identity}<option value={identity.name}>{identity.name}</option>{/each}</select></label>
              <label>{$t('可提供的帮助')}<textarea bind:value={applyAbility} maxlength="200" rows="2" placeholder={$t('例如：负责结构设计与打样')}></textarea></label>
              <label>{$t('可投入时间')}<input bind:value={applyTime} maxlength="100" placeholder={$t('例如：每周 10 小时、周末')} /></label>
              <label>{$t('补充说明')}<textarea bind:value={applyMessage} maxlength="500" rows="3" placeholder={$t('例如：我可以负责结构设计与打样。')}></textarea></label>
              {#if data.confidentialityRequested}<label class="agreement-check"><input type="checkbox" bind:checked={acceptTerms} />{$t('我同意保密协议')}</label>{/if}
              {#if applyError}<p class="message error" role="alert">{$t(applyError)}</p>{/if}
              <button type="button" class="primary" on:click={applyToProject} disabled={applying || !applyProfession || !applyAbility.trim() || (data.confidentialityRequested && !acceptTerms)}>{applying ? $t('正在提交…') : $t(data.joinMode === 'open' ? '直接加入' : '提交申请')}</button>
            </section>
          {:else if data.applicationPending}
            <p class="message success" role="status">{$t('申请已提交，等待管理员审批。')}</p>
          {:else if data.alreadyMember}
            <p class="message success" role="status">{$t('你已加入此项目。')}</p>
          {:else}
            <section class="project-apply"><p>{$t('该项目当前不可加入。')}</p></section>
          {/if}
        </main>
      {/if}
    {:else if id}
      {#if pageAction === 'content'}
        <header class="project-content-heading">
          <div><h1>{data.title}</h1>{#if data.projectNumber}<small class="project-number">{data.projectNumber}</small>{/if}</div>
          {#if data.canFollow || data.canApply}<div class="project-detail-actions">
            {#if data.canFollow}<div class="follow-row">
              <button type="button" class:following={data.following} class="follow-button" on:click={toggleFollow} disabled={followBusy}>
                <span aria-hidden="true">{data.following ? '♥' : '♡'}</span>
                {data.following ? $t('已关注') : $t('关注项目')}
              </button>
              {#if followError}<span class="follow-error">{$t(followError)}</span>{/if}
            </div>{/if}
            {#if data.canApply}<a class="primary" href={'/showcase/' + encodeURIComponent(data.id) + '/apply'}>{$t(data.joinMode === 'open' ? '加入项目' : '申请加入')}</a>{/if}
          </div>{/if}
        </header>
        <nav class="project-content-tabs" role="tablist" aria-label={$t('项目页面分类')}>
          <button id="project-tab-content" type="button" role="tab" aria-selected={projectContentTab === 'content'} aria-controls="project-panel-content" class:active={projectContentTab === 'content'} on:click={() => projectContentTab = 'content'}>{$t('项目内容')}</button>
          <button id="project-tab-people" type="button" role="tab" aria-selected={projectContentTab === 'people'} aria-controls="project-panel-people" class:active={projectContentTab === 'people'} on:click={() => projectContentTab = 'people'}>{$t('人员安排')}</button>
          <button id="project-tab-planning" type="button" role="tab" aria-selected={projectContentTab === 'planning'} aria-controls="project-panel-planning" class:active={projectContentTab === 'planning'} on:click={() => projectContentTab = 'planning'}>{$t('项目规划')}</button>
          <button id="project-tab-progress" type="button" role="tab" aria-selected={projectContentTab === 'progress'} aria-controls="project-panel-progress" class:active={projectContentTab === 'progress'} on:click={() => projectContentTab = 'progress'}>{$t('项目进度')}</button>
        </nav>
      {:else}
      <a class="project-back-link" href="/showcase">{$t('返回项目列表')}</a>
      <header class="project-detail-head">
        <div class="project-meta">{#if data.projectNumber}<span class="project-number">{data.projectNumber}</span>{/if}{#if data.difficulty}<span class="project-grade-tag">{$t('级别')}<span class={`rank rank-text project-grade rank-${difficultyRank(data.difficulty)}`}>{data.difficulty}</span></span>{:else}<span class="rank-pending">{$t('级别')} {$t('待定')}</span>{/if}<span class:done={data.status === 'completed'} class="project-status">{statusLabel(data.status)}</span>{#if data.currentStage}<span class="project-stage">{$t('当前阶段')}：{data.currentStage}</span>{/if}</div>
        <div class="project-title-row">
          <h1>{projectInfo.title || data.title}</h1>
          <div class="project-detail-actions">
            {#if data.canFollow}<div class="follow-row">
              <button type="button" class:following={data.following} class="follow-button" on:click={toggleFollow} disabled={followBusy}>
                <span aria-hidden="true">{data.following ? '♥' : '♡'}</span>
                {data.following ? $t('已关注') : $t('关注项目')}
              </button>
              {#if followError}<span class="follow-error">{$t(followError)}</span>{/if}
            </div>{/if}
            <a class="primary" href={'/showcase/' + encodeURIComponent(data.id) + '/content'} target="_blank" rel="noopener">{$t('进入项目内容')}</a>
          </div>
        </div>
        <p class="project-title-meta"><span>{$t('发起人')}：<RedactedText text={data.creatorName || $t('未填写')} hidden={!!data.creatorRedacted} /></span><span>{$t('发布时间：{date} · {time}更新', { date: data.publishedAt ? formatDate(data.publishedAt) : $t('未填写'), time: relativeUpdateTime(data.updated || data.publishedAt) })}</span></p>
        {#if data.coverUrl}<img class="project-detail-cover" src={data.coverUrl} alt={data.title} />{:else}<div class="project-cover-placeholder project-detail-cover" aria-hidden="true"><span>HPA HUB</span></div>{/if}
        <section class="project-section project-introduction" aria-labelledby="project-introduction-title">
          <h2 id="project-introduction-title">{$t('项目简介')}</h2>
          <p class="project-description">{projectInfo.summary || $t('未填写')}</p>
        </section>
        <section class="project-information" aria-label={$t('项目信息')}>
          <div class="project-information-heading">
            <h2>{$t('项目信息')}</h2>
            {#if projectVersions.length > 1}<div class="project-version-picker"><span>{$t('版本')}</span><Select bind:value={selectedProjectVersion} ariaLabel={$t('版本')} options={projectVersionOptions} disabled={projectVersionLoading} on:value={selectPublicProjectVersion} /></div>{/if}
          </div>
          {#if projectVersions.length}<p class="project-version-message project-version-editor">{$t('当前版本修改者')}：{selectedProjectVersionEditor || $t('未填写')}</p>{/if}
          {#if projectVersionLoading}<p class="project-version-message">{$t('加载版本中…')}</p>{/if}
          {#if projectVersionError}<p class="project-version-message" role="alert">{$t(projectVersionError)}</p>{/if}
          <div class="project-info-table-wrap"><table class="project-info-table"><tbody>
            <tr><th scope="row">{$t('负责人')}</th><td><RedactedText text={data.ownerName || $t('未填写')} hidden={!!data.ownerRedacted} />{#if data.updated}<span class="info-secondary"> · {$t('更新于')} {formatDate(data.updated)}</span>{/if}</td></tr>
            <tr><th scope="row">{$t('管理员')}</th><td>{#if data.managers?.length}{#each data.managers as manager, index}{#if index}、{/if}<RedactedText text={manager.name || $t('未填写')} hidden={!!manager.redacted} />{/each}{:else}{$t('未填写')}{/if}</td></tr>
            <tr><th scope="row">{$t('赞助者')}</th><td>{projectInfo.sponsor || $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('危险性')}</th><td>{projectInfo.dangerLevel ? $t(({ low: '低', medium: '中', high: '高', extreme: '极高' })[projectInfo.dangerLevel] || projectInfo.dangerLevel) : $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('难度')}</th><td>{projectInfo.taskDifficulty ? $t(({ easy: '简单', normal: '一般', hard: '困难', extreme: '极难' })[projectInfo.taskDifficulty] || projectInfo.taskDifficulty) : $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('项目设置')}</th><td class="info-tags"><span>{$t('是否接受赞助')}：{$t(projectInfo.acceptsSponsorship ? '是' : '否')}</span><span>{$t('允许他人管理')}：{$t(projectInfo.allowOthersManagement ? '是' : '否')}</span><span>{$t('是否需要保密')}：{$t(projectInfo.confidentialityRequested ? '是' : '否')}</span></td></tr>
            <tr><th scope="row">{$t('项目需要')}</th><td>{#if projectInfo.projectNeeds?.length}{projectInfo.projectNeeds.map((need) => $t(({ funding: '资金支持', technical: '技术支持', equipment: '设备支持', venue: '场地支持', manpower: '人手支持', promotion: '宣传支持', emotional: '自定义需求' })[need] || need) + (projectInfo.projectNeedDetails?.[need] ? '：' + projectInfo.projectNeedDetails[need] : '') + (data.satisfiedProjectNeeds?.includes(need) ? ' · ' + $t('已满足') : '')).join(' · ')}{:else}{$t('未填写')}{/if}</td></tr>
            <tr><th scope="row">{$t('发起人可提供')}</th><td>{#if projectInfo.providerOffers?.length}{projectInfo.providerOffers.map((offer) => $t(({ technical: '技术', funding: '资金', equipment: '设备', venue: '场地', manpower: '人手', promotion: '宣传', title: '头衔认证', custom: '自定义需求' })[offer] || offer) + (projectInfo.providerOfferDetails?.[offer] ? '：' + projectInfo.providerOfferDetails[offer] : '')).join(' · ')}{:else}{$t('未填写')}{/if}</td></tr>
            <tr><th scope="row">{$t('协作方式')}</th><td>{projectInfo.collaborationMode ? $t(projectInfo.collaborationMode === 'independent' ? '独立项目' : '协作项目') : $t('未填写')}</td></tr>
            {#if projectInfo.collaborationMode === 'collaborative'}<tr><th scope="row">{$t('加入方式')}</th><td>{$t(projectInfo.joinMode === 'open' ? '自由加入' : '申请加入')}</td></tr>{/if}
            <tr><th scope="row">{$t('计划开始日期')}</th><td>{projectInfo.plannedStartDate ? formatDate(projectInfo.plannedStartDate) : $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('时间安排')}</th><td>{projectInfo.scheduleNote || $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('状态原因')}</th><td>{projectInfo.statusReason || $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('项目性质')}</th><td>{projectInfo.projectNature ? $t(({ commercial: '商业盈利', learning: '学习交流', showcase: '技术展示', research: '科学研究' })[projectInfo.projectNature]) : $t('未填写')}</td></tr>
            <tr><th scope="row">{$t('重复项目')}</th><td>{#if projectInfo.repeatable}{$t('是')} · {$t('每位参与者最多完成次数')}：{projectInfo.repeatLimit}{:else}{$t('否')}{/if}</td></tr>
            <tr><th scope="row">{$t('预计周期')}</th><td>{#if projectInfo.longTerm}{$t('长期项目')}{:else if projectInfo.estimatedDurationDays}{projectInfo.estimatedDurationDays} {$t('天')}{:else}{$t('未填写')}{/if}</td></tr>
          </tbody></table></div>
        </section>
      </header>
      {/if}
      {#if pageAction === 'content'}
      {#if projectContentTab === 'content'}
        <div id="project-panel-content" role="tabpanel" aria-labelledby="project-tab-content">
          <section class="project-section">{#if data.description}<MarkdownContent text={data.description} />{:else}<p>{$t('未填写')}</p>{/if}</section>
          {#if data.confidentialityRequested && data.confidentialityTerms}<section class="project-section"><h2>{$t('保密协议')}</h2><p class="project-description">{data.confidentialityTerms}</p></section>{/if}
        </div>
      {/if}
      {#if projectContentTab === 'content'}
      {#if data.canRequestImprovement}
        <section class="project-apply" aria-labelledby="project-improvement-title">
          <h2 id="project-improvement-title">{$t('申请改进')}</h2>
          <p>{$t('这个项目已经完成，你可以提出改进方向或补充方案。')}</p>
          <textarea bind:value={improvementMessage} maxlength="500" rows="3" placeholder={$t('例如：我想改进外壳结构，降低装配难度。')}></textarea>
          {#if data.confidentialityRequested}
            <label class="agreement-check"><input type="checkbox" bind:checked={acceptTerms} />{$t('我同意保密协议')}</label>
          {/if}
          {#if improvementError}<p class="message error" role="alert">{$t(improvementError)}</p>{/if}
          <button type="button" class="primary" on:click={requestImprovement} disabled={improving || (data.confidentialityRequested && !acceptTerms)}>{improving ? $t('正在提交…') : $t('提交改进申请')}</button>
        </section>
      {:else if data.improvementPending}
        <p class="message success" role="status">{$t(improvementNotice || '改进申请已提交，等待管理员审批。')}</p>
      {:else if data.applicationPending}
        <p class="message success" role="status">{$t(applyNotice || '申请已提交，等待管理员审批。')}</p>
      {:else if data.alreadyMember}
        <p class="message success" role="status">{$t('你已加入此项目。')}</p>
        {#if data.repeatable}
          <section class="project-apply">
            <h2>{$t('重复任务完成')} · {data.viewerCompletionCount || 0}/{data.repeatLimit}</h2>
            {#if data.canRequestCompletion && !data.departureRequest && !data.removalRequest}
              <p>{$t('完成一次任务后提交说明，项目管理者审核通过后会计入你的完成项目；项目会继续开放。')}</p>
              <textarea bind:value={completionMessage} maxlength="5000" rows="4" placeholder={$t('请说明本次完成的任务或成果')}></textarea>
              {#if completionError}<p class="message error" role="alert">{$t(completionError)}</p>{/if}
              <button type="button" class="primary" on:click={submitCompletionRequest} disabled={completionBusy || !completionMessage.trim()}>{completionBusy ? $t('正在提交…') : $t('申请任务完成')}</button>
            {:else if data.viewerCompletionPending}
              <p class="message success" role="status">{$t('完成申请已提交，等待项目管理者审核。')}</p>
            {:else if (data.viewerCompletionCount || 0) >= data.repeatLimit}
              <p>{$t('你已达到该项目的个人完成次数上限。')}</p>
            {/if}
          </section>
        {/if}
        {#if data.departureRequest}
          <p class="message success" role="status">{$t(data.departureRequest.status === 'pending_admin' ? '退出申请已转交管理员审核。' : '退出申请已提交，等待项目发起人在48小时内处理。')}</p>
        {:else if data.removalRequest}
          <section class="project-apply">
            <h2>{$t('项目发起人申请你离开项目')}</h2><p>{$t('申请原因')}：{data.removalRequest.reason}</p>
            {#if data.removalRequest.status === 'pending_member'}
              <p>{$t('请在48小时内同意或拒绝；拒绝或超时将转交管理员审核。')}</p>
              <button type="button" class="primary" on:click={() => respondToRemoval('approve')} disabled={managementBusy}>{$t('同意请离')}</button>
              <button type="button" class="secondary" on:click={() => respondToRemoval('reject')} disabled={managementBusy}>{$t('拒绝并交管理员审核')}</button>
            {:else}<p class="message success">{$t('请离申请已转交管理员审核。')}</p>{/if}
          </section>
        {:else if data.canRequestLeave}
          <div class="project-leave-action">
            <button type="button" class="secondary" on:click={() => showLeaveForm = true}>{$t('退出项目')}</button>
          </div>
          {#if showLeaveForm}
            <section class="project-apply">
              <h2>{$t('申请退出项目')}</h2><p>{$t('说明退出原因，项目发起人将在48小时内同意或拒绝；拒绝或超时后交管理员审核。')}</p>
              <textarea bind:value={leaveReason} maxlength="2000" rows="3" placeholder={$t('请填写退出原因（必填）')}></textarea>
              {#if leaveError}<p class="message error" role="alert">{$t(leaveError)}</p>{/if}
              <button type="button" class="secondary" on:click={submitLeaveRequest} disabled={leaveBusy || !leaveReason.trim()}>{leaveBusy ? $t('正在提交…') : $t('提交退出申请')}</button>
            </section>
          {/if}
        {/if}
      {:else if !token}
        <p class="project-apply-hint"><a href="/sign-in">{$t('登录')}</a>{$t('后可申请加入或改进。')}</p>
      {/if}
      {/if}
      {#if projectContentTab === 'planning'}
        <section id="project-panel-planning" class="project-section" role="tabpanel" aria-labelledby="project-tab-planning">
          <h2>{$t('项目规划')}</h2>
          <dl class="project-plan-list">
            <div><dt>{$t('计划开始日期')}</dt><dd>{data.plannedStartDate ? formatDate(data.plannedStartDate) : $t('未填写')}</dd></div>
            <div><dt>{$t('预计周期')}</dt><dd>{#if data.longTerm}{$t('长期项目')}{:else if data.estimatedDurationDays}{data.estimatedDurationDays} {$t('天')}{:else}{$t('未填写')}{/if}</dd></div>
            <div><dt>{$t('时间安排')}</dt><dd>{data.scheduleNote || $t('未填写')}</dd></div>
          </dl>
          <section class="timeline-preview" aria-labelledby="timeline-preview-title">
            <div class="timeline-heading">
              <div><p class="timeline-eyebrow">{$t(timelineTestProjectEnabled ? 'JSON 导入 · 本地测试数据' : '交互原型 · 示例数据')}</p><h3 id="timeline-preview-title">{timelineTestProjectEnabled ? timelineTestProjectData.name : $t('项目时间轴')}</h3><p>{$t(timelineTestProjectEnabled ? '17个任务 · 计划 {date} 完成' : '三位成员 · 预计 {date} 完成 · 每个事件可串联进展', { date: timelineDay(timelineTicks[3]) })}</p></div>
              <div class="timeline-toolbar"><button type="button" class="timeline-start-button" on:click={openTimelineEventForm}><span aria-hidden="true">＋</span>{$t('添加事件')}</button><button type="button" class="timeline-manage-button" on:click={openTimelineManager}>{$t('管理事件')}</button></div>
            </div>
            {#if timelineEventFormOpen}
              <div class="timeline-dialog-backdrop" use:portalToBody><section class="timeline-dialog" role="dialog" aria-modal="true" aria-labelledby="timeline-add-dialog-title">
                <div class="timeline-dialog-heading"><h3 id="timeline-add-dialog-title">{$t('添加事件')}</h3><button type="button" aria-label={$t('关闭')} on:click={() => timelineEventFormOpen = false}>×</button></div>
                <form class="timeline-dialog-form" on:submit|preventDefault={createDemoTimelineEvent}>
                  <label><span>{$t('事件类型')}</span><Select value={timelineEventKind} ariaLabel={$t('事件类型')} options={[{ value: 'independent', label: $t('独立事件') }, { value: 'continuous', label: $t('连续事件') }]} on:value={(change) => timelineEventKind = change.detail} /></label>
                  {#if timelineEventKind === 'continuous'}<label><span>{$t('前置事件')}</span><Select value={timelineEventParentId} ariaLabel={$t('前置事件')} options={demoTimelineBranches.filter((branch) => branch.status !== 'waiting').map((branch) => ({ value: String(branch.id), label: branch.customTitle ? branch.title : $t(branch.title) }))} on:value={(change) => timelineEventParentId = change.detail} /></label>{/if}
                  <label><span>{$t('事件名称')}</span><input bind:value={timelineEventTitle} maxlength="160" required /></label>
                  <div class="timeline-color-field"><span>{$t('分支颜色')}</span>{#if timelineEventKind === 'continuous'}<span class="timeline-inherited-color"><i style={`--swatch-color:${timelineEventParentColor()}`}></i>{$t('与前置事件一致')}</span>{:else}<div class="timeline-color-options" role="group" aria-label={$t('分支颜色')}>{#each timelineBranchColors as color, colorIndex (color)}<button type="button" class="timeline-color-option" class:active={timelineEventColor === color} aria-label={$t('选择第 {number} 个分支颜色', { number: colorIndex + 1 })} aria-pressed={timelineEventColor === color} title={color} style={`--swatch-color:${color}`} on:click={() => timelineEventColor = color}></button>{/each}</div>{/if}</div>
                  <label><span>{$t('开始时间')}</span><input type="datetime-local" bind:value={timelineEventStartedAt} required /></label>
                  <label><span>{$t('预计结束时间')}</span><input type="datetime-local" bind:value={timelineEventExpectedEndAt} required /></label>
                  {#if timelineEventFormError}<p class="timeline-dialog-error" role="alert">{timelineEventFormError}</p>{/if}
                  <div class="timeline-dialog-actions"><button type="button" class="timeline-manage-button" on:click={() => timelineEventFormOpen = false}>{$t('取消')}</button><button type="submit" class="timeline-start-button">{$t('添加事件')}</button></div>
                </form>
              </section></div>
            {/if}
            {#if timelineManagerOpen}
              <div class="timeline-dialog-backdrop" use:portalToBody><section class="timeline-dialog" role="dialog" aria-modal="true" aria-labelledby="timeline-manage-dialog-title">
                <div class="timeline-dialog-heading"><h3 id="timeline-manage-dialog-title">{$t('管理事件')}</h3><button type="button" aria-label={$t('关闭')} on:click={() => timelineManagerOpen = false}>×</button></div>
                <div class="timeline-dialog-form">
                  <label><span>{$t('选择事件')}</span><Select value={timelineManageBranchId} ariaLabel={$t('选择事件')} options={demoTimelineBranches.filter((branch) => branch.status === 'active').map((branch) => ({ value: String(branch.id), label: branch.customTitle ? branch.title : $t(branch.title) }))} on:value={(change) => { selectTimelineManagedBranch(change.detail); timelineManageError = ''; }} /></label>
                  <label><span>{$t('管理操作')}</span><Select value={timelineManageAction} ariaLabel={$t('管理操作')} options={[{ value: 'progress', label: $t('更新进度') }, { value: 'forecast', label: $t('添加预计事件') }, { value: 'status', label: $t('更新状态') }, { value: 'complete', label: $t('完成事件') }]} on:value={(change) => { timelineManageAction = change.detail; timelineManageError = ''; }} /></label>
                  {#if timelineManageAction === 'progress' || timelineManageAction === 'forecast'}
                    <form class="timeline-dialog-form nested" on:submit|preventDefault={timelineManageAction === 'progress' ? addManagedProgress : addManagedForecast}>
                      <label><span>{$t('事件名称')}</span><input bind:value={timelineProgressTitle} maxlength="160" required /></label>
                      <label><span>{timelineManageAction === 'forecast' ? $t('预计事件时间') : $t('进度时间')}</span><input type="datetime-local" bind:value={timelineProgressAt} required /></label>
                      <label><span>{$t('事件卡片内容')}</span><textarea bind:value={timelineProgressComment} maxlength="500" rows="3"></textarea></label>
                      {#if timelineManageAction === 'forecast'}<label class="timeline-dialog-checkbox"><input type="checkbox" bind:checked={timelineProgressCompletes} /><span>{$t('设为预计完成')}</span></label>{/if}
                      {#if timelineManageError}<p class="timeline-dialog-error" role="alert">{timelineManageError}</p>{/if}
                      <div class="timeline-dialog-actions"><button type="button" class="timeline-manage-button" on:click={() => timelineManagerOpen = false}>{$t('取消')}</button><button type="submit" class="timeline-start-button">{$t(timelineManageAction === 'progress' ? '添加进展卡片' : '添加预计事件')}</button></div>
                    </form>
                  {:else if timelineManageAction === 'status'}
                    <div class="timeline-dialog-form nested">
                      <label><span>{$t('选择事件卡片')}</span><Select value={timelineManageEventAt} ariaLabel={$t('选择事件卡片')} options={demoTimelineBranches.find((branch) => String(branch.id) === timelineManageBranchId)?.events.map((event) => ({ value: event.at, label: `${event.custom ? event.title : $t(event.title)} · ${timelineDate(event.at)}` })) || []} on:value={(change) => selectTimelineManagedStatusEvent(change.detail)} /></label>
                      <label><span>{$t('事件状态')}</span><Select value={timelineManageStatus} ariaLabel={$t('事件状态')} options={[{ value: 'completed', label: $t('完成') }, { value: 'smooth', label: $t('顺利') }, { value: 'blocked', label: $t('遇阻') }, { value: 'help', label: $t('求助') }]} on:value={(change) => timelineManageStatus = change.detail} /></label>
                      {#if timelineManageError}<p class="timeline-dialog-error" role="alert">{timelineManageError}</p>{/if}
                      <div class="timeline-dialog-actions"><button type="button" class="timeline-manage-button" on:click={() => timelineManagerOpen = false}>{$t('取消')}</button><button type="button" class="timeline-start-button" on:click={updateManagedEventStatus}>{$t('更新状态')}</button></div>
                    </div>
                  {:else}
                    <p class="timeline-dialog-hint">{$t('完成后会标记事件终点，并自动开始等待中的连续事件。')}</p>
                    {#if timelineManageError}<p class="timeline-dialog-error" role="alert">{timelineManageError}</p>{/if}
                    <div class="timeline-dialog-actions"><button type="button" class="timeline-manage-button" on:click={() => timelineManagerOpen = false}>{$t('取消')}</button><button type="button" class="timeline-start-button" on:click={completeManagedEvent}>{$t('完成事件')}</button></div>
                  {/if}
                </div>
              </section></div>
            {/if}
            <div class="timeline-cycle-mode" role="group" aria-label={$t('项目周期类型')}>
              <span>{$t('项目周期类型')}</span>
              <button type="button" class:active={timelineCycleMode === 'fixed'} aria-pressed={timelineCycleMode === 'fixed'} on:click={() => timelineCycleMode = 'fixed'}>{$t('固定周期')}</button>
              <button type="button" class:active={timelineCycleMode === 'unspecified'} aria-pressed={timelineCycleMode === 'unspecified'} on:click={() => timelineCycleMode = 'unspecified'}>{$t('周期未定')}</button>
              <button type="button" class:active={timelineCycleMode === 'long-term'} aria-pressed={timelineCycleMode === 'long-term'} on:click={() => timelineCycleMode = 'long-term'}>{$t('长期项目')}</button>
            </div>
            <div class="timeline-month"><span>{$t('项目开始')}</span><strong title={timelineDate(timelineTicks[0])}>{timelineDay(timelineTicks[0])}</strong><span class="timeline-month-rule"></span><strong title={timelineDate(timelineTicks[3])}>{timelineDay(timelineTicks[3])}</strong><span>{#if timelineCycleMode === 'fixed'}{$t('项目周期结束')} · {timelineDay(timelineTicks[3])}{:else}{$t('当前显示范围末端')} · {$t(timelineCycleMode === 'long-term' ? '长期项目' : '周期未定')}{/if}</span></div>
            <div class="timeline-with-spacing">
              <div class="timeline-spacing-rail">
                <label class="timeline-spacing-control">
                  <span>{$t('每日间距')}</span>
                  <input type="range" min="20" max="88" step="4" value={timelineDaySpacing} aria-label={$t('调整每日时间间距')} on:input={(event) => timelineDaySpacing = Number(event.currentTarget.value)} />
                  <output>{timelineDaySpacing}px</output>
                </label>
                <div class="timeline-participant-list" role="group" aria-label={$t('项目参与者')}>
                  {#each timelineParticipantItems as participant (participant.name)}
                    <span class="timeline-participant-marker" style={`--participant-color:${participant.color}`} role="img" aria-label={participant.name}><span class="timeline-avatar">{participant.initials}</span></span>
                  {/each}
                </div>
              </div>
              <div class="timeline-scroll-group" use:timelineHorizontalScroll>
              <div class="timeline-scroll-top" role="region" aria-label={$t('时间轴横向滚动')} tabindex="0">
                <div class="timeline-zone-scroll-content">
                  <div class="timeline-zone-heading technical" style={`left:184px;width:${timelineZoneWidth('technical')}px`}>{$t('技术区')}</div>
                  <div class="timeline-zone-heading auxiliary" style={`left:${timelineZoneStart('auxiliary')}px;width:${timelineZoneWidth('auxiliary')}px`}>{$t('辅助区')}</div>
                </div>
              </div>
              <div class="timeline-scroll">
              <div class="timeline-chart" style={`height:${timelineLayout.height}px;--axis-top:100px;--scroll-left:0px;--today-y:${timelinePosition(timelineTodayAt)};--lane-count:${timelineDisplayLaneCount()};--lane-step:${timelineLaneStep}px`}>
                <div class="timeline-zone-divider" style={`left:${timelineZoneStart('auxiliary') - 40}px`}></div>
                <div class="timeline-main-axis"></div>
                <div class="timeline-main-axis-future"></div>
                {#each timelineDayTicks as tick (tick)}
                  <div class={`timeline-major-point ${timelineDayKey(tick) === timelineTodayDate ? 'today' : ''} ${Date.parse(tick) > timelineTodayStart ? 'future' : ''} ${tick === timelineTicks[3] ? (timelineCycleMode === 'fixed' ? 'deadline' : 'range-end') : ''}`} style={`--point-y:${timelinePosition(tick)}`} title={timelineDate(tick)}><i></i><span>{timelineDay(tick)}{#if timelineDayKey(tick) === timelineTodayDate}<em>{$t('今天')}</em>{/if}</span></div>
                {/each}
                {#each timelineMainAxisSegments(demoTimelineBranches) as segment (segment.key)}
                  <div class="timeline-axis-connector" style={`--point-y:${timelinePosition(`${segment.day}T00:00:00+08:00`)};--segment-color:${segment.color};--segment-left:${segment.left};--segment-width:${segment.width}`}></div>
                {/each}
                {#if timelineCycleMode !== 'fixed'}<div class="timeline-project-open-end" style={`--point-y:${timelinePosition(timelineTicks[3])}`} role="img" aria-label={$t(timelineCycleMode === 'long-term' ? '长期项目没有固定终点' : '项目周期终点未定')}>{timelineCycleMode === 'long-term' ? '∞' : '?'}</div>{/if}
                {#each demoTimelineBranches.filter((item) => timelineTestProjectEnabled || item.status !== 'waiting') as branch (branch.id)}
                  <div class={`timeline-branch ${branch.side} ${branch.color} ${branch.status === 'waiting' ? 'waiting' : ''} ${branch.collapsed ? 'collapsed' : ''}`} style={`--branch-color:${timelineBranchColor(branch)};--start-y:${timelinePosition(timelineBranchStart(branch))};--end-y:${timelinePosition(branch.endedAt || timelineBranchSolidEnd(branch))};--forecast-y:${timelinePosition(branch.endedAt ? branch.endedAt : timelineBranchFutureStart(branch))};--branch-end-y:${timelinePosition(timelineBranchDisplayEnd(branch))};--forecast-end-y:${timelinePosition(timelineForecastEnd(branch))};--lane:${timelineDisplayLane(branch)}px`}>
                    {#if branch.status !== 'waiting'}<div class="timeline-branch-path"></div>{/if}
                    {#if branch.status !== 'completed'}<div class="timeline-branch-forecast"></div>{/if}
                    {#if branch.status !== 'waiting'}<div class="timeline-branch-connector start" role="img" aria-label={`${$t('事件开始')} ${timelineDate(branch.startedAt)}`} title={`${$t('事件开始')} ${timelineDate(branch.startedAt)}`}><i class="axis-node"></i><i class="lane-node"></i></div>{/if}
                    {#if branch.endedAt}<div class="timeline-branch-connector end" role="img" aria-label={`${$t('事件结束')} ${timelineDate(branch.endedAt)}`} title={`${$t('事件结束')} ${timelineDate(branch.endedAt)}`}><i class="axis-node"></i><i class="lane-node"></i></div>{/if}
                    {#if branch.status !== 'completed'}
                      <div class="timeline-branch-connector forecast-end" role="img" aria-label={timelineForecastLabel(branch, $t('预计完成'), $t('预计结束时间'), $t('项目周期结束'), $t('长期项目没有固定终点'), $t('项目周期终点未定'))} title={timelineForecastLabel(branch, $t('预计完成'), $t('预计结束时间'), $t('项目周期结束'), $t('长期项目没有固定终点'), $t('项目周期终点未定'))}><i class="lane-node"></i></div>
                    {/if}
                    <div class="timeline-end-label head"><strong>{branch.customTitle ? branch.title : $t(branch.title)}</strong></div>
                    {#each timelineEventGroups(branch) as eventGroup (eventGroup.day)}
                      <div class={`timeline-event-node state-${timelineEventGroupStatus(eventGroup)} ${timelineEventGroupPlanned(eventGroup) ? 'planned' : ''} ${eventGroup.events.some((event) => event.completion) ? 'completion' : ''}`} style={`--point-y:${timelinePosition(eventGroup.at)}`}>
                        {#if branch.status !== 'waiting' && !timelineEventGroupPlannedCompletion(eventGroup)}<i class="axis-node" title={eventGroup.events.map((event) => timelineDate(event.at)).join('\n')}></i>{/if}<i class="lane-node"></i>
                        <article class={`timeline-event-card state-${timelineEventGroupStatus(eventGroup)} ${timelineEventGroupPlanned(eventGroup) ? 'planned' : ''} ${eventGroup.events.some((event) => event.completion) ? 'completion' : ''}`}>
                          <div class="timeline-event-list">
                            {#each eventGroup.events as event (event.at)}
                              <div class={`timeline-event-entry state-${event.status || 'smooth'} ${event.planned ? 'planned' : ''} ${event.at === branch.startedAt || event.completion ? 'no-time' : ''}`}>
                                {#if event.at !== branch.startedAt && !event.completion}<time datetime={event.at} title={timelineDate(event.at)}>{timelineTime(event.at)}</time>{/if}
                                <div title={event.custom ? event.comment : $t(event.comment)}><strong>{event.titleKey ? $t(event.title) : event.custom ? event.title : $t(event.title)}</strong></div>
                              </div>
                            {/each}
                          </div>
                        </article>
                      </div>
                    {/each}
                    {#each demoTimelineBranches.filter((child) => child.dependsOn === branch.id && child.status === 'waiting') as waitingBranch (waitingBranch.id)}
                      <div class={`timeline-waiting-node ${waitingBranch.color}`} style={`--branch-color:${timelineBranchColor(waitingBranch)};--waiting-color:${timelineBranchColor(waitingBranch)};--point-y:${timelinePosition(timelineWaitingParentPoint(branch, waitingBranch))};--waiting-offset:calc(${timelinePosition(timelineWaitingPoint(branch, waitingBranch))} - ${timelinePosition(timelineWaitingParentPoint(branch, waitingBranch))});--parent-lane:${timelineDisplayLane(branch)}px;--lane:${timelineDisplayLane(waitingBranch)}px`}>
                        <div class="timeline-waiting-connector"></div><i class="timeline-waiting-child" title={timelineDate(timelineWaitingPoint(branch, waitingBranch))}></i>
                        <div class="timeline-waiting-label"><small>{$t('等待前置事件完成')}</small></div>
                      </div>
                    {/each}
                  </div>
                {/each}
              </div>
              </div>
              </div>
            </div>
            <p class="timeline-mobile-hint">{$t('横向滚动查看时间轴')}</p>
            <p class="timeline-demo-note">{$t('时间轴按天排列，具体时间显示在事件卡片中。')} {#if timelineTestProjectEnabled}{$t('JSON只提供日期和进度；日内时间按09:00和17:00演示，成员按任务类别映射。')}{/if} {$t('这是可操作的界面预览，操作仅保存在当前页面。')}</p>
          </section>
        </section>
      {/if}
      {#if projectContentTab === 'people' && management}
        <section class="project-section">
          <h2>{$t('项目管理')}</h2>
          {#if managementError}<p class="message error" role="alert">{$t(managementError)}</p>{/if}
          {#if management.members?.length}<h3>{$t('成员身份设置')}</h3>
            <p class="muted">{$t('可同时选择多个身份。')}</p>
            {#each management.members as member}
              <div class="management-row member-role-row"><span>{member.name}</span><label><input type="checkbox" checked={member.coreMember} disabled={managementBusy} on:change={(event) => updateManagement('members/' + encodeURIComponent(member.id) + '/roles', { coreMember: event.currentTarget.checked, sponsorMember: member.sponsorMember })} />{$t('核心成员')}</label><label><input type="checkbox" checked={member.sponsorMember} disabled={managementBusy} on:change={(event) => updateManagement('members/' + encodeURIComponent(member.id) + '/roles', { coreMember: member.coreMember, sponsorMember: event.currentTarget.checked })} />{$t('赞助商')}</label></div>
            {/each}
          {/if}
          {#if management.requests.length}<h3>{$t('加入申请')}</h3>
            {#each management.requests as request}
              <div class="management-row"><span>{request.name} · {$t(request.source === 'improvement' ? '申请改进' : '申请加入')} {request.profession} {request.ability} {request.time} {request.message}</span><button type="button" disabled={managementBusy} on:click={() => updateManagement('applications/' + encodeURIComponent(request.id), { status: 'accepted' })}>{$t('通过')}</button><button type="button" disabled={managementBusy} on:click={() => updateManagement('applications/' + encodeURIComponent(request.id), { status: 'rejected' })}>{$t('拒绝')}</button></div>
            {/each}
          {/if}
          {#if management.completionRequests?.length}<h3>{$t('任务完成申请')}</h3>
            {#each management.completionRequests as request}
              <div class="management-row"><span>{request.name} · {$t('第 {number} 次', { number: request.number })} · {request.message}</span><button type="button" class="primary" disabled={managementBusy} on:click={() => updateManagement('completion-requests/' + encodeURIComponent(request.id), { decision: 'approve' })}>{$t('通过并计入完成项目')}</button><button type="button" class="secondary" disabled={managementBusy} on:click={() => updateManagement('completion-requests/' + encodeURIComponent(request.id), { decision: 'reject' })}>{$t('拒绝')}</button></div>
            {/each}
          {/if}
          {#if management.isOwner && management.departureRequests?.some((request) => request.type === 'leave' && request.status === 'pending_owner')}
            <h3>{$t('退出申请')}</h3>
            {#each management.departureRequests.filter((request) => request.type === 'leave' && request.status === 'pending_owner') as request}
              <div class="management-row"><span>{request.memberName}：{request.reason} · {$t('截止')} {new Date(request.expiresAt).toLocaleString()}</span><button type="button" class="primary" disabled={managementBusy} on:click={() => updateManagement('departure-requests/' + encodeURIComponent(request.id) + '/owner-response', { decision: 'approve' })}>{$t('同意退出')}</button><button type="button" class="secondary" disabled={managementBusy} on:click={() => updateManagement('departure-requests/' + encodeURIComponent(request.id) + '/owner-response', { decision: 'reject' })}>{$t('拒绝并交管理员审核')}</button></div>
            {/each}
          {/if}
          {#if management.isOwner && management.titleAwardAvailable}
            <h3>{$t('项目头衔授予')} · {management.titleAwardName}</h3>
            <p>{$t('项目完成后，可向已加入的参与者授予此头衔。')}</p>
            {#each management.members as member}
              <div class="management-row"><span>{member.name}</span>{#if member.titleAwarded}<span class="muted">{$t('已授予')}</span>{:else}<button type="button" class="primary" disabled={managementBusy} on:click={() => awardProjectTitle(member)}>{$t('授予头衔')}</button>{/if}</div>
            {/each}
          {/if}
          {#if management.canAssign}<h3>{$t('项目管理权')}</h3>
            {#each management.members as member}
              <div class="management-row"><span>{member.name}</span><button type="button" disabled={managementBusy || member.id === management.viewerId} on:click={() => updateManagement('managers/' + encodeURIComponent(member.id), { manager: !member.manager })}>{$t(member.manager ? '撤销管理权' : '授予管理权')}</button></div>
            {/each}
          {/if}
          {#if management.isOwner}<h3>{$t('请离参与者')}</h3>
            {#each management.members.filter((member) => member.id !== management.viewerId) as member}
              <div class="management-row"><span>{member.name}{#if member.departureRequest}<span class="muted"> · {$t(member.departureRequest.status === 'pending_admin' ? '管理员审核中' : '等待参与者回应')}</span>{/if}</span>
                {#if !member.departureRequest}<button type="button" class="secondary" on:click={() => removalTarget = removalTarget === member.id ? '' : member.id}>{$t('申请请离')}</button>{/if}
              </div>
              {#if removalTarget === member.id}<div class="management-row"><textarea bind:value={removalReason} maxlength="2000" rows="2" placeholder={$t('请填写请离原因（必填）')}></textarea><button type="button" class="primary" disabled={managementBusy || !removalReason.trim()} on:click={() => submitRemovalRequest(member)}>{$t('提交请离申请')}</button></div>{/if}
            {/each}
          {/if}
        </section>
      {/if}
      {#if projectContentTab === 'progress'}
        <section id="project-panel-progress" role="tabpanel" aria-labelledby="project-tab-progress">
          <div class="project-meta"><span class:done={data.status === 'completed'} class="project-status">{statusLabel(data.status)}</span>{#if data.currentStage}<span class="project-stage">{$t('当前阶段')}：{data.currentStage}</span>{/if}</div>
          {#if data.stages?.length}
            <section class="project-section">
              <h2>{$t('项目阶段')}</h2>
              <ol class="project-stages">
                {#each data.stages as stage}
                  <li class:current={stage.current}>
                    <strong>{stage.name}</strong>
                    {#if stage.description}<p>{stage.description}</p>{/if}
                    <span class="project-stage-state">{stage.completedAt ? $t('已完成') : stage.current ? $t('当前阶段') : $t('未开始')}</span>
                  </li>
                {/each}
              </ol>
            </section>
          {:else}
            <p class="project-section">{$t('未填写')}</p>
          {/if}
        </section>
      {/if}
      {#if projectContentTab === 'people'}
      <section id="project-panel-people" class="project-section" role="tabpanel" aria-labelledby="project-tab-people">
        <h2>{$t('人物关系图')}</h2>
        <div class="relationship-map">
          <article class="relationship-node relationship-root" class:connected={relationshipMembers.length > 0}>
            {#if data.ownerRedacted}<span class="relationship-avatar hidden" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{:else if data.ownerAvatarUrl}<img class="relationship-avatar" src={data.ownerAvatarUrl} alt="" loading="lazy" />{:else}<span class="relationship-avatar" aria-hidden="true"></span>{/if}
            <div class="relationship-copy"><span class="relationship-role">{$t('负责人')}</span><strong><RedactedText text={data.ownerName || '—'} hidden={!!data.ownerRedacted} /></strong></div>
          </article>
          {#if relationshipMembers.length}
            <ul class="relationship-branches">
              {#each relationshipMembers as member}
                <li><article class="relationship-node">
                  {#if member.redacted}<span class="relationship-avatar hidden" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{:else if member.avatarUrl}<img class="relationship-avatar" src={member.avatarUrl} alt="" loading="lazy" />{:else}<span class="relationship-avatar" aria-hidden="true"></span>{/if}
                  <div class="relationship-copy"><strong><RedactedText text={member.name || '—'} hidden={!!member.redacted} />{#if member.duties}<span class="relationship-duty"> · <RedactedText text={member.duties} hidden={!!member.redacted} /></span>{/if}</strong>{#if member.coreMember || member.sponsorMember}<div class="relationship-roles">{#if member.coreMember}<span>{$t('核心成员')}</span>{/if}{#if member.sponsorMember}<span>{$t('赞助商')}</span>{/if}</div>{/if}</div>
                </article></li>
              {/each}
            </ul>
          {:else}<p class="relationship-empty">{$t('暂无协作成员。')}</p>{/if}
        </div>
      </section>
      {/if}
      {/if}
    {:else}
      <h1>{$t('项目大厅')}</h1>
      <p>{$t('浏览公开的共创项目。')}</p>
      <div class="hall-toolbar">
        <input type="search" bind:value={hallQuery} placeholder={$t('搜索项目名称、简介或负责人')} aria-label={$t('搜索项目')} />
        <div class="hall-sort"><span>{$t('排序')}</span><Select bind:value={hallSort} ariaLabel={$t('排序')} options={[{ value: 'latest', label: $t('最新发布') }, { value: 'hot', label: $t('热度') }, { value: 'difficulty', label: $t('项目级别') }, { value: 'participants', label: $t('参与人数') }]} /></div>
      </div>
      <div class="hall-filters">
        <div class="filter-row" role="group" aria-label={$t('项目状态')}><button type="button" class:active={!hallStatus} on:click={() => hallStatus = ''}>{$t('全部')}</button>{#each hallStatuses as status}<button type="button" class:active={hallStatus === status} on:click={() => hallStatus = hallStatus === status ? '' : status}>{$t(statusLabels[status])}</button>{/each}</div>
        <div class="filter-row" role="group" aria-label={$t('项目性质')}><button type="button" class:active={!hallNature} on:click={() => hallNature = ''}>{$t('全部')}</button>{#each Object.entries(natureLabels) as [value, label]}<button type="button" class:active={hallNature === value} on:click={() => hallNature = hallNature === value ? '' : value}>{$t(label)}</button>{/each}</div>
      </div>
      <p class="hall-count">{$t('已加载 {count} 个项目', { count: items.length })}</p>
      {#if hallProjects.length}
        <div class="public-grid">
          {#each hallProjects as project}
            <a class="public-card project-card project-card-link" href={'/showcase/' + encodeURIComponent(project.id)}>
              <div class="project-card-tabs" aria-label={$t('项目信息')}>
                <span class="project-card-tab project-id-tab">{project.projectNumber || '—'}</span>
                <span class="project-card-tab project-level-tab">{$t('级别')}{#if project.difficulty}<span class={`rank rank-text project-grade rank-${difficultyRank(project.difficulty)}`}>{project.difficulty}</span>{:else}{$t('待定')}{/if}</span>
                <span class="project-card-tab project-status" class:done={project.status === 'completed'}>{statusLabel(project.status)}</span>
              </div>
              <h2>{project.title}</h2>
              {#if project.coverUrl}<img class="project-card-cover" src={project.coverUrl} alt={project.title} loading="lazy" />{:else}<div class="project-cover-placeholder project-card-cover" aria-hidden="true"><span>HPA HUB</span></div>{/if}
              <div class="project-people">
                <div class="project-person-row"><span class="people-label">{$t('发起人')}</span>{#if project.creatorRedacted}<span class="people-avatar hidden" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span><span class="people-name">{$t('资料隐藏')}</span>{:else if project.creatorAvatarUrl}<img class="people-avatar" src={project.creatorAvatarUrl} alt={project.creatorName || ''} loading="lazy" /><span class="people-name">{project.creatorName || $t('待加入')}</span>{:else if project.creatorName}<span class="people-avatar" aria-hidden="true"></span><span class="people-name">{project.creatorName}</span>{:else}<span class="people-name">{$t('待加入')}</span>{/if}</div>
                <div class="project-person-row"><span class="people-label">{$t('核心成员')}</span><span class="core-member-avatars">{#if project.coreMembers?.length}{#each project.coreMembers as member}<span class="core-member-item">{#if member.redacted}<span class="people-avatar hidden" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{:else if member.avatarUrl}<img class="people-avatar" src={member.avatarUrl} alt={member.name} title={member.name} loading="lazy" />{:else}<span class="people-avatar" title={member.name} aria-label={member.name}></span>{/if}</span>{/each}{#if project.coreMembersHasMore}<span class="core-member-more" title={$t('还有更多核心成员')} aria-label={$t('还有更多核心成员')}>…</span>{/if}{:else if project.creatorRedacted}<span class="people-avatar hidden" title={$t('资料隐藏')} aria-label={$t('资料隐藏')}></span>{:else if project.creatorAvatarUrl}<img class="people-avatar" src={project.creatorAvatarUrl} alt={project.creatorName || ''} title={project.creatorName || ''} loading="lazy" />{:else if project.creatorName}<span class="people-avatar" title={project.creatorName} aria-label={project.creatorName}></span>{:else}<span class="people-name">{$t('待加入')}</span>{/if}</span></div>
                <div class="project-person-row"><span class="people-label">{$t('赞助商')}</span>{#if project.sponsorMembers?.length || project.sponsor}<span class="sponsor-member-list">{#each project.sponsorMembers || [] as member}<span class="sponsor-member-item">{#if member.avatarUrl}<img class="people-avatar" src={member.avatarUrl} alt={member.name} loading="lazy" />{:else}<span class="people-avatar" aria-hidden="true"></span>{/if}<span class="people-name">{member.name}</span></span>{/each}{#if project.sponsor}<span class="people-name">{project.sponsor}</span>{/if}</span>{:else}<span class="people-name">{$t('待加入')}</span>{/if}</div>
              </div>
              <p class="project-owner">{$t('参与人数')}：{project.participantCount || 0} · {$t('关注度')}：{project.followCount || 0}</p>
              <p class="project-owner">{$t('创建于：{date} · {time}更新', { date: project.publishedAt ? formatDate(project.publishedAt) : '—', time: relativeUpdateTime(project.updated || project.publishedAt) })}</p>
            </a>
          {/each}
        </div>
      {:else}<p>{$t(items.length ? '没有符合筛选条件的项目。' : '暂无公开项目。')}</p>{/if}
      {#if projectPageError}<p role="alert">{projectPageError}</p>{/if}
      {#if projectHasMore}<InfiniteScroll hasMore={projectHasMore} loading={projectPageLoading} error={projectPageError} on:load={loadMoreProjects} />{/if}
    {/if}
  {:else}<h1>{$t('页面不存在')}</h1><a href="/">{$t('返回首页')}</a>{/if}
</main>

<style>
  .redacted-avatar { display:inline-block; background:#000; }
  .redacted-image { display:inline-block; width:80px; height:80px; background:#000; border-radius:var(--radius-sm); }
  .public-hero {
    position: relative;
    overflow: hidden;
    padding: 48px 44px;
    margin: 8px 0 42px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: linear-gradient(135deg, var(--surface), var(--surface-elevated));
    box-shadow: var(--shadow-md);
  }
  .hero-orb {
    position: absolute;
    right: -46px;
    top: -46px;
    width: 280px;
    height: 280px;
    border-radius: 50%;
    border: 1px dashed rgba(15, 138, 95, 0.28);
    display: grid;
    place-items: center;
    pointer-events: none;
  }
  .hero-orb span {
    position: absolute;
    width: 72%;
    height: 72%;
    border-radius: 50%;
    border: 1px solid rgba(15, 138, 95, 0.22);
  }
  .hero-orb span:nth-child(2) {
    width: 40%;
    height: 40%;
    background: radial-gradient(circle, rgba(24, 181, 125, 0.26), rgba(15, 138, 95, 0.04) 70%);
    border-style: dashed;
  }
  .hero-badge {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 5px 12px;
    margin-bottom: 16px;
    border-radius: 999px;
    border: 1px solid var(--border-strong);
    background: rgba(255, 255, 255, 0.78);
    color: var(--accent-deep);
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.1em;
  }
  .hero-badge i {
    display: inline-block;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--accent-bright);
    animation: mint-pulse 2.4s ease-in-out infinite;
  }
  .public-hero h1 {
    position: relative;
    font-size: clamp(34px, 5.2vw, 56px);
    line-height: 1.12;
    letter-spacing: -0.035em;
    margin: 0 0 12px;
    color: var(--ink-primary);
  }
  .hero-en {
    position: relative;
    margin: 0 0 8px;
    font-family: var(--font-mono);
    font-size: 13px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--accent);
    font-weight: 600;
  }
  .hero-motto {
    position: relative;
    margin: 0;
    max-width: 52ch;
    color: var(--ink-secondary);
    font-size: 16px;
    line-height: 1.75;
  }
  .hero-disclaimer {
    position: relative;
    display: block;
    max-width: 66ch;
    margin: 18px 0 0;
    padding: 9px 13px;
    border: 1px dashed var(--border-default);
    border-radius: var(--radius-sm);
    background: var(--surface-soft);
    color: var(--ink-muted);
    font-size: 12px;
    line-height: 1.75;
  }
  .disclaimer-mark {
    margin-right: 7px;
    color: var(--accent);
    font-weight: 700;
  }
  .disclaimer-sign {
    margin-left: 4px;
    color: var(--ink-subtle);
    white-space: normal;
    overflow-wrap: anywhere;
  }
  .disclaimer-tag {
    margin-left: 2px;
    padding: 0;
    color: var(--accent-deep);
    font-family: var(--font-mono), monospace;
    font-size: 11.5px;
    letter-spacing: -0.01em;
    vertical-align: baseline;
    white-space: nowrap;
  }
  .disclaimer-corrupt {
    color: var(--danger);
    font-family: var(--font-mono), monospace;
    letter-spacing: 0.02em;
  }
  .hero-actions {
    position: relative;
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    margin: 24px 0 0;
  }
  .hero-actions a {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-height: 44px;
    padding: 10px 20px;
    border-radius: var(--radius-sm);
    border: 1px solid var(--border-default);
    background: var(--surface-elevated);
    color: var(--accent-deep);
    text-decoration: none;
    font-size: 13.5px;
    font-weight: 600;
    box-shadow: var(--shadow-xs);
    transition: transform var(--t-fast) var(--ease-out), background-color var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out), box-shadow var(--t-fast) var(--ease-out);
  }
  .hero-actions a:first-child {
    border-color: transparent;
    background: linear-gradient(135deg, var(--accent), var(--accent-deep));
    color: #fff;
    box-shadow: var(--shadow-glow);
  }
  .hero-actions a:hover {
    transform: translateY(-2px);
  }
  .hero-actions a:focus-visible {
    outline: 2px solid var(--accent-bright);
    outline-offset: 3px;
  }
  .hero-actions a:first-child:hover {
    background: linear-gradient(135deg, var(--accent-bright), var(--accent));
  }
  .hero-actions a:not(:first-child):hover {
    background: var(--surface-tint);
    border-color: var(--border-strong);
  }
  .project-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-bottom: 10px; }
  .project-meta .project-number { margin: 0; }
  .project-status { display: inline-block; padding: 3px 10px; border: 1px solid var(--border-default); border-radius: 999px; background: var(--surface-soft); color: var(--ink-secondary); font-size: 12px; font-weight: 500; }
  .project-status.done { background: var(--surface-tint); border-color: var(--border-strong); color: var(--accent-deep); }
  .project-apply { max-width: 640px; margin: 18px 0; padding: 20px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); box-shadow: var(--shadow-sm); }
  .project-apply h2 { margin: 0 0 6px; font-size: 16px; }
  .project-apply p { margin: 0 0 10px; color: var(--ink-muted); font-size: 13px; }
  .project-apply textarea { width: 100%; padding: 10px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; resize: vertical; }
  .project-apply label { display: grid; gap: 5px; margin-bottom: 10px; color: var(--ink-secondary); font-size: 13px; font-weight: 500; }
  .project-apply input { width: 100%; padding: 9px 10px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  .project-apply select { width: 100%; min-height: 44px; padding: 9px 10px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  .project-apply input:focus, .project-apply select:focus, .project-apply textarea:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-glow); outline: none; }
  .project-apply .agreement { white-space: pre-wrap; }
  .project-apply .agreement-check { display: flex; align-items: center; gap: 8px; }
  .project-apply .agreement-check input { width: auto; }
  .project-apply .message { margin: 8px 0; }
  .project-apply-hint { color: var(--ink-muted); font-size: 13px; }
  .project-leave-action { display: flex; justify-content: flex-end; margin: 18px 0; }
  .follow-row { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin: -8px 0 18px; }
  .project-title-row { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
  .project-title-row h1 { flex: 1; min-width: 0; }
  .project-title-meta { display: flex; flex-wrap: wrap; gap: 8px 20px; margin: -2px 0 12px; color: var(--ink-muted); font-size: 13px; }
  .project-content-heading { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin: 24px 0 32px; padding-bottom: 18px; border-bottom: 1px solid var(--border-subtle); }
  .project-content-heading h1 { margin: 8px 0 0; }
  .project-content-tabs { display: flex; gap: 4px; margin: -12px 0 24px; overflow-x: auto; border-bottom: 1px solid var(--border-subtle); }
  .project-content-tabs button { position: relative; flex: 0 0 auto; padding: 10px 12px 11px; border: 0; border-radius: var(--radius-sm) var(--radius-sm) 0 0; background: transparent; color: var(--ink-secondary); font-size: 13px; cursor: pointer; }
  .project-content-tabs button:hover { background: var(--surface-tint); color: var(--ink-primary); }
  .project-content-tabs button.active { color: var(--ink-primary); font-weight: 600; }
  .project-content-tabs button.active::after { position: absolute; right: 8px; bottom: 0; left: 8px; height: 2px; border-radius: 2px 2px 0 0; background: var(--accent); content: ''; }
  .project-content-tabs button:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
  .project-plan-list { display: grid; gap: 10px; margin: 0; }
  .project-plan-list div { display: grid; grid-template-columns: minmax(130px, 200px) 1fr; gap: 12px; padding: 12px 14px; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); background: var(--surface); }
  .project-plan-list dt { color: var(--ink-muted); }
  .project-plan-list dd { margin: 0; color: var(--ink-primary); white-space: pre-wrap; }
  .timeline-preview { margin-top: 28px; padding: 24px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: linear-gradient(145deg, var(--surface-elevated), var(--surface-soft)); box-shadow: var(--shadow-xs); }
  .timeline-heading { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
  .timeline-heading h3 { margin: 3px 0 4px; font-size: 20px; }
  .timeline-heading p { margin: 0; color: var(--ink-muted); font-size: 13px; }
  .timeline-heading .timeline-eyebrow { color: var(--accent-deep); font-size: 11px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; }
  .timeline-toolbar { display: flex; flex: none; flex-wrap: wrap; gap: 8px; }
  .timeline-start-button { display: inline-flex; min-height: 40px; align-items: center; gap: 7px; padding: 8px 13px; border: 1px solid var(--accent); border-radius: var(--radius-sm); background: var(--accent); color: #fff; font-weight: 650; cursor: pointer; }
  .timeline-start-button:hover { background: var(--accent-deep); }
  .timeline-manage-button { display: inline-flex; min-height: 40px; align-items: center; justify-content: center; padding: 8px 13px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font-weight: 600; cursor: pointer; }
  .timeline-manage-button:hover { background: var(--surface-tint); }
  .timeline-dialog-backdrop { position: fixed; inset: 0; z-index: 120; display: grid; place-items: center; padding: 18px; background: rgb(4 12 8 / 64%); }
  .timeline-dialog { width: min(480px, 100%); max-height: min(88vh, 760px); overflow-y: auto; padding: 20px; border: 1px solid var(--border-default); border-radius: var(--radius-md); background: var(--surface-elevated); color: var(--ink-primary); box-shadow: var(--shadow-lg); }
  .timeline-dialog-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
  .timeline-dialog-heading h3 { margin: 0; font-size: 18px; }
  .timeline-dialog-heading > button { width: 34px; height: 34px; border: 1px solid var(--border-default); border-radius: 8px; background: var(--surface-soft); color: var(--ink-primary); font-size: 20px; cursor: pointer; }
  .timeline-dialog-form { display: grid; gap: 12px; }
  .timeline-dialog-form.nested { margin-top: 2px; padding-top: 12px; border-top: 1px solid var(--border-subtle); }
  .timeline-dialog-form label { display: grid; gap: 6px; color: var(--ink-secondary); font-size: 12px; }
  .timeline-color-field { display: grid; gap: 8px; color: var(--ink-secondary); font-size: 12px; }
  .timeline-color-options { display: grid; grid-template-columns: repeat(5, 32px); gap: 8px; width: max-content; padding: 2px; }
  .timeline-inherited-color { display: inline-flex; align-items: center; gap: 8px; color: var(--ink-muted); }
  .timeline-inherited-color i { width: 18px; height: 18px; border: 2px solid var(--surface-elevated); border-radius: 50%; background: var(--swatch-color); box-shadow: 0 0 0 1px var(--border-subtle); }
  .timeline-color-option { width: 30px; height: 30px; padding: 0; border: 2px solid var(--surface-elevated); border-radius: 50%; background: var(--swatch-color); box-shadow: 0 0 0 1px var(--border-subtle); cursor: pointer; }
  .timeline-color-option.active { outline: 2px solid var(--ink-primary); outline-offset: 2px; }
  .timeline-color-option:focus-visible { outline: 2px solid var(--accent-bright); outline-offset: 3px; }
  .timeline-dialog-form input, .timeline-dialog-form textarea { width: 100%; min-height: 42px; padding: 9px 10px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  .timeline-dialog-form label.timeline-dialog-checkbox { display: flex; align-items: center; gap: 8px; }
  .timeline-dialog-form label.timeline-dialog-checkbox input { width: 16px; min-height: 16px; margin: 0; }
  .timeline-dialog-form textarea { min-height: 76px; resize: vertical; }
  .timeline-dialog-form input:focus-visible, .timeline-dialog-form textarea:focus-visible { outline: 2px solid var(--accent-bright); outline-offset: 1px; }
  .timeline-dialog-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }
  .timeline-dialog-error { margin: 0; color: var(--danger, #c53f4b); font-size: 12px; }
  .timeline-dialog-hint { margin: 2px 0; color: var(--ink-muted); font-size: 12px; line-height: 1.5; }
  .timeline-cycle-mode { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; margin-top: 16px; color: var(--ink-muted); font-size: 10px; }
  .timeline-cycle-mode > span { margin-right: 3px; }
  .timeline-cycle-mode button { padding: 5px 8px; border: 1px solid var(--border-default); border-radius: 6px; background: var(--surface-elevated); color: var(--ink-muted); font-size: 10px; cursor: pointer; }
  .timeline-cycle-mode button.active { border-color: var(--accent); background: var(--surface-tint); color: var(--accent-deep); font-weight: 650; }
  .timeline-month { display: flex; align-items: center; gap: 10px; margin: 27px 0 12px; color: var(--ink-muted); font-size: 11px; }
  .timeline-month strong { color: var(--ink-primary); font-variant-numeric: tabular-nums; }
  .timeline-month-rule { height: 1px; flex: 1; background: linear-gradient(90deg, var(--accent), var(--border-subtle)); }
  .timeline-with-spacing { display: flex; min-width: 0; align-items: stretch; gap: 8px; }
  .timeline-spacing-rail { position: sticky; top: 72px; z-index: 6; display: flex; width: 78px; min-height: 170px; box-sizing: border-box; flex: none; align-items: center; justify-content: center; align-self: flex-start; gap: 7px; margin-top: 76px; padding: 8px 4px; border: 1px solid var(--border-subtle); border-radius: 8px; background: color-mix(in srgb, var(--surface-elevated) 92%, var(--accent)); }
  .timeline-spacing-control { display: flex; height: 100%; align-items: center; justify-content: space-around; gap: 5px; color: var(--ink-muted); font-size: 9px; }
  .timeline-spacing-control > span { writing-mode: vertical-rl; }
  .timeline-spacing-control input { width: 14px; height: 112px; margin: 0; accent-color: var(--accent-bright); direction: rtl; writing-mode: vertical-lr; cursor: ns-resize; }
  .timeline-spacing-control output { writing-mode: vertical-rl; font-size: 8px; font-variant-numeric: tabular-nums; }
  .timeline-spacing-control input:focus-visible { outline: 1px solid var(--accent-bright); outline-offset: 2px; }
  .timeline-scroll-group { min-width: 0; }
  .timeline-scroll-top { position: sticky; top: 72px; z-index: 8; box-sizing: border-box; height: 44px; margin-bottom: 4px; overflow-x: auto; overflow-y: hidden; overscroll-behavior-x: contain; border: 1px solid var(--border-subtle); border-radius: 7px; background: var(--surface-elevated); scrollbar-color: var(--border-strong) var(--surface-elevated); scrollbar-width: thin; }
  .timeline-zone-scroll-content { position: relative; height: 31px; }
  .timeline-scroll-top::-webkit-scrollbar { height: 10px; }
  .timeline-scroll-top::-webkit-scrollbar-track { border-radius: 6px; background: var(--surface-elevated); }
  .timeline-scroll-top::-webkit-scrollbar-thumb { border: 2px solid var(--surface-elevated); border-radius: 6px; background: var(--border-strong); }
  .timeline-scroll-top:focus-visible { outline: 1px solid var(--accent-bright); outline-offset: 1px; }
  .timeline-scroll { overflow-x: auto; overflow-y: clip; overscroll-behavior-x: contain; scrollbar-width: none; }
  .timeline-scroll::-webkit-scrollbar { display: none; }
  .timeline-chart { --axis-x: calc(112px + var(--scroll-left, 0px)); position: relative; width: max(100%, calc(320px + var(--lane-count) * var(--lane-step))); min-width: 1500px; margin: 14px 0 8px; }
  .timeline-zone-heading { position: absolute; top: 0; z-index: 5; display: flex; height: 30px; box-sizing: border-box; align-items: center; justify-content: flex-start; padding: 0 10px; border: 1px solid var(--border-subtle); border-radius: 6px; background: color-mix(in srgb, var(--surface-elevated) 86%, var(--accent)); color: var(--ink-primary); font-size: 11px; font-weight: 700; letter-spacing: .08em; pointer-events: none; }
  .timeline-zone-heading.auxiliary { border-color: color-mix(in srgb, var(--accent-deep) 52%, var(--border-subtle)); background: color-mix(in srgb, var(--surface-elevated) 88%, var(--accent-deep)); }
  .timeline-zone-divider { position: absolute; top: 42px; bottom: 0; z-index: 1; border-left: 1px dashed var(--border-strong); opacity: .7; pointer-events: none; }
  .timeline-main-axis { position: absolute; top: var(--axis-top); bottom: calc(100% - var(--today-y)); left: var(--axis-x); width: 2px; background: linear-gradient(var(--accent-bright), var(--accent-deep)); transform: translateX(-1px); }
  .timeline-main-axis-future { position: absolute; top: var(--today-y); bottom: 0; left: var(--axis-x); width: 2px; background: repeating-linear-gradient(to bottom, var(--accent-bright) 0 4px, transparent 4px 8px); transform: translateX(-1px); }
  .timeline-major-point { position: absolute; top: var(--point-y); right: 0; left: 0; z-index: 1; height: 0; }
  .timeline-major-point::before { position: absolute; top: 0; right: 0; left: var(--axis-x); border-top: 1px solid var(--border-subtle); content: ''; }
  .timeline-major-point i { position: absolute; top: -4px; left: var(--axis-x); width: 8px; height: 8px; border: 1px solid var(--surface-elevated); border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 1px var(--accent); transform: translateX(-50%); }
  .timeline-major-point.deadline i { width: 12px; height: 12px; background: var(--accent-deep); box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent-deep) 18%, transparent); }
  .timeline-major-point.range-end i { background: var(--surface-elevated); box-shadow: 0 0 0 1px var(--border-strong); }
  .timeline-major-point.today i { top: -5px; width: 11px; height: 11px; background: var(--accent-bright); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent-bright) 20%, transparent); }
  .timeline-major-point.today { z-index: 3; }
  .timeline-major-point.today::before { left: 0; border-top: 2px solid var(--accent-bright); }
  .timeline-major-point span { position: absolute; top: 0; right: calc(100% - var(--axis-x) + 10px); color: var(--ink-muted); font-size: 10px; font-variant-numeric: tabular-nums; line-height: 1; white-space: nowrap; transform: translateY(-50%); }
  .timeline-major-point.today span { color: var(--accent-bright); font-weight: 700; }
  .timeline-major-point.today em { margin-left: 5px; font-size: 9px; font-style: normal; }
  .timeline-axis-connector { position: absolute; top: var(--point-y); z-index: 2; left: var(--segment-left); width: var(--segment-width); border-top: 1px dashed var(--segment-color); pointer-events: none; }
  .timeline-branch { --branch-color: var(--accent); position: absolute; inset: 0; }
  .timeline-branch.mint { --branch-color: #57a77a; }
  .timeline-branch.peach { --branch-color: #d47e51; }
  .timeline-branch.lilac { --branch-color: #9271bd; }
  .timeline-branch.blue { --branch-color: #5485c0; }
  .timeline-branch-path { position: absolute; top: var(--start-y); bottom: calc(100% - var(--end-y)); left: var(--lane); width: 3px; border-radius: 4px; background: var(--branch-color); }
  .timeline-branch-forecast { position: absolute; top: var(--forecast-y); bottom: calc(100% - var(--branch-end-y)); left: var(--lane); width: 3px; border-radius: 4px; background: repeating-linear-gradient(to bottom, var(--branch-color) 0 4px, transparent 4px 8px); }
  .timeline-branch-connector { position: absolute; right: 0; left: 0; height: 1px; background: none; }
  .timeline-branch-connector.start { top: var(--start-y); }
  .timeline-branch-connector.end { top: var(--end-y); }
  .timeline-branch-connector.forecast-end { top: var(--forecast-end-y); height: 0; border: 0; background: none; }
  .timeline-project-open-end { position: absolute; bottom: 0; left: var(--axis-x); z-index: 3; display: flex; width: 22px; height: 22px; align-items: center; justify-content: center; border: 1px dashed var(--accent-deep); border-radius: 50%; background: var(--surface-elevated); color: var(--accent-deep); font-size: 15px; font-weight: 700; line-height: 1; transform: translateX(-50%); }
  .timeline-branch-connector i, .timeline-event-node > i { position: absolute; top: 0; width: 9px; height: 9px; border: 2px solid var(--surface-elevated); border-radius: 50%; background: var(--branch-color); box-shadow: 0 0 0 1px var(--branch-color); transform: translate(-50%, -50%); }
  .timeline-branch-connector .axis-node, .timeline-event-node .axis-node { left: var(--axis-x); }
  .timeline-branch-connector .lane-node, .timeline-event-node .lane-node { left: var(--lane); }
  .timeline-end-label { position: absolute; z-index: 2; display: grid; gap: 3px; color: var(--ink-primary); font-size: 10px; line-height: 1.3; }
  .timeline-end-label.head { top: var(--start-y); left: var(--lane); width: calc(var(--lane-step) - 16px); justify-items: center; text-align: center; transform: translate(-50%, -100%); padding-bottom: 4px; }
  .timeline-end-label.tail { top: var(--end-y); padding-top: 6px; }
  .timeline-end-label.forecast-tail { top: var(--forecast-end-y); }
  .timeline-end-label { left: calc(var(--lane) + 12px); width: 240px; }
  .timeline-end-label strong { font-size: 11px; overflow-wrap: anywhere; }
  .timeline-end-label small { color: var(--ink-muted); font-size: 9px; font-variant-numeric: tabular-nums; white-space: nowrap; }
  .timeline-event-node { position: absolute; top: var(--point-y); right: 0; left: 0; height: 0; }
  .timeline-event-card { position: absolute; top: 0; width: max-content; max-width: calc(var(--lane-step) - 22px); min-width: 0; min-height: 0; padding: 4px 6px; border: 1px solid color-mix(in srgb, var(--branch-color) 40%, transparent); border-radius: 8px; background: var(--surface-elevated); box-shadow: var(--shadow-xs); }
  .timeline-event-list { display: grid; width: max-content; max-width: 100%; gap: 2px; }
  .timeline-event-entry { display: grid; grid-template-columns: 34px max-content; gap: 5px; align-items: center; min-height: 16px; }
  .timeline-event-entry.no-time { grid-template-columns: max-content; gap: 0; }
  .timeline-event-entry + .timeline-event-entry { padding-top: 2px; border-top: 1px solid var(--border-subtle); }
  .timeline-event-entry time { color: var(--branch-color); font-size: 9px; font-variant-numeric: tabular-nums; }
  .timeline-event-entry strong { display: block; max-width: 5em; overflow: hidden; font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
  .timeline-event-node.planned > i { border-style: dashed; background: var(--surface-elevated); }
  .timeline-event-card.planned { border-style: dashed; background: color-mix(in srgb, var(--surface-elevated) 88%, var(--branch-color)); }
  .timeline-event-card.planned.completion { border-color: var(--branch-color); background: color-mix(in srgb, var(--surface-elevated) 78%, var(--branch-color)); }
  .timeline-event-node.completion > i { width: 12px; height: 12px; border-width: 3px; }
  .timeline-event-node.state-completed, .timeline-event-card.state-completed { --event-state-color: #788698; }
  .timeline-event-node.state-smooth, .timeline-event-card.state-smooth { --event-state-color: #438d72; }
  .timeline-event-node.state-blocked, .timeline-event-card.state-blocked,
  .timeline-event-node.state-help, .timeline-event-card.state-help { --event-state-color: #c53f4b; }
  .timeline-event-node > i { background: var(--event-state-color, var(--branch-color)); box-shadow: 0 0 0 1px var(--event-state-color, var(--branch-color)); }
  .timeline-event-card.state-completed, .timeline-event-card.state-smooth,
  .timeline-event-card.state-blocked, .timeline-event-card.state-help { border-color: color-mix(in srgb, var(--event-state-color) 56%, transparent); }
  .timeline-event-node.state-smooth > i, .timeline-event-card.state-smooth:not(.planned) { animation: timeline-soft-breathe 4s ease-in-out infinite; }
  .timeline-event-node.state-help > i, .timeline-event-card.state-help:not(.planned) { animation: timeline-help-flash 1.15s ease-in-out infinite; }
  @keyframes timeline-soft-breathe { 0%, 100% { opacity: .72; box-shadow: 0 0 0 1px var(--event-state-color), 0 0 0 0 color-mix(in srgb, var(--event-state-color) 0%, transparent); } 50% { opacity: 1; box-shadow: 0 0 0 1px var(--event-state-color), 0 0 0 4px color-mix(in srgb, var(--event-state-color) 17%, transparent); } }
  @keyframes timeline-help-flash { 0%, 100% { border-color: color-mix(in srgb, var(--event-state-color) 48%, transparent); opacity: .68; } 50% { border-color: var(--event-state-color); opacity: 1; box-shadow: 0 0 0 3px color-mix(in srgb, var(--event-state-color) 20%, transparent); } }
  .timeline-event-node.state-help > i { animation-name: timeline-help-dot; }
  @keyframes timeline-help-dot { 0%, 100% { opacity: .55; box-shadow: 0 0 0 1px var(--event-state-color); } 50% { opacity: 1; box-shadow: 0 0 0 1px var(--event-state-color), 0 0 0 5px color-mix(in srgb, var(--event-state-color) 24%, transparent); } }
  @media (prefers-reduced-motion: reduce) { .timeline-event-node.state-smooth > i, .timeline-event-card.state-smooth, .timeline-event-node.state-help > i, .timeline-event-card.state-help { animation: none; } }
  .timeline-event-card { left: calc(var(--lane) + 12px); }
  .timeline-event-card strong { display: block; font-size: 10px; }
  .timeline-event-card p { margin: 2px 0 0; color: var(--ink-muted); font-size: 9px; line-height: 1.35; }
  .timeline-avatar { display: inline-flex; width: 34px; height: 34px; flex: none; align-items: center; justify-content: center; border: 1px solid var(--border-subtle); border-radius: 50%; color: #20352a; font-size: 13px; font-weight: 700; }
  .timeline-avatar.mint { background: #d9f1e2; }
  .timeline-avatar.peach { background: #f8e1d3; }
  .timeline-avatar.lilac { background: #e8e0f5; }
  .timeline-avatar.blue { background: #dceafa; }
  .timeline-avatar.custom { background: color-mix(in srgb, var(--branch-color) 22%, white); }
  .timeline-participant-list { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; }
  .timeline-participant-marker { position: relative; display: flex; align-items: center; padding-left: 5px; }
  .timeline-participant-marker::before { position: absolute; top: 9px; left: 0; width: 18px; height: 12px; border-radius: 5px; background: var(--participant-color); content: ''; }
  .timeline-participant-marker .timeline-avatar { position: relative; width: 26px; height: 26px; border-color: var(--participant-color); background: color-mix(in srgb, var(--participant-color) 28%, white); font-size: 10px; }
  .timeline-waiting-node { position: absolute; top: var(--point-y); right: 0; left: 0; z-index: 2; height: 0; }
  .timeline-waiting-node.mint { --waiting-color: #57a77a; }
  .timeline-waiting-node.peach { --waiting-color: #d47e51; }
  .timeline-waiting-node.lilac { --waiting-color: #9271bd; }
  .timeline-waiting-node.blue { --waiting-color: #5485c0; }
  .timeline-waiting-connector { position: absolute; top: 0; left: var(--lane); height: var(--waiting-offset); border-left: 1px dashed var(--waiting-color); }
  .timeline-waiting-child { position: absolute; top: var(--waiting-offset); width: 8px; height: 8px; border: 2px solid var(--surface-elevated); border-radius: 50%; background: var(--waiting-color); box-shadow: 0 0 0 1px var(--waiting-color); transform: translate(-50%, -50%); }
  .timeline-waiting-connector::after { position: absolute; top: 0; left: calc(min(var(--parent-lane), var(--lane)) - var(--lane)); width: max(calc(var(--lane) - var(--parent-lane)), calc(var(--parent-lane) - var(--lane))); border-top: 1px dashed var(--waiting-color); content: ''; }
  .timeline-waiting-child { left: var(--lane); }
  .timeline-waiting-label { position: absolute; top: var(--waiting-offset); left: calc(var(--lane) + 12px); width: max-content; max-width: 180px; padding: 5px; border: 1px dashed var(--waiting-color); border-radius: 7px; background: var(--surface-elevated); transform: translateY(-50%); }
  .timeline-waiting-label small { color: var(--ink-muted); font-size: 8px; }
  .timeline-branch.collapsed .timeline-end-label.tail { opacity: 0; pointer-events: none; }
  .timeline-branch.collapsed .timeline-event-node, .timeline-branch.collapsed .timeline-waiting-node { display: none; }
  .timeline-branch.collapsed .timeline-end-label.head { top: var(--start-y); left: calc(var(--lane) + 8px); width: calc(var(--lane-step) - 16px); padding: 0; transform: translateY(-50%); }
  .timeline-branch.collapsed .timeline-end-label.head small { display: none; }
  .timeline-branch.collapsed .timeline-end-label.head strong { font-size: 10px; }
  .timeline-branch.collapsed .timeline-end-label.head small { font-size: 8px; }
  .timeline-branch.collapsed .timeline-event-card { width: 112px; min-height: 0; padding: 4px 25px 4px 4px; border-color: transparent; background: transparent; box-shadow: none; }
  .timeline-branch.collapsed .timeline-event-card strong, .timeline-branch.collapsed .timeline-event-card p { display: none; }
  .timeline-demo-note { margin: 15px 0 0; color: var(--ink-muted); font-size: 10px; text-align: right; }
  .project-detail-actions { display: flex; flex: none; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 8px; }
  .project-detail-actions .follow-row { margin: 0; }
  .project-detail-actions button { white-space: nowrap; }
  .follow-button { display: inline-flex; align-items: center; gap: 6px; padding: 7px 14px; border: 1px solid var(--border-default); border-radius: 999px; background: var(--surface-elevated); color: var(--accent-deep); font-size: 13px; font-weight: 600; transition: background-color var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out), transform var(--t-fast) var(--ease-out); }
  .follow-button:hover:not(:disabled) { background: var(--surface-tint); border-color: var(--border-strong); transform: translateY(-1px); }
  .follow-button.following { border-color: #e3bcc4; background: #fff4f6; color: #a84358; }
  .follow-error { color: var(--danger); font-size: 12px; }
  .confirmed { color: var(--accent-deep); font-size: 12px; font-weight: 600; }
  .project-stage { color: var(--ink-muted); font-size: 12px; }
  .project-owner { margin: 0 0 10px; color: var(--ink-muted); font-size: 13px; }
  .project-people { display: grid; gap: 8px; margin: 0 0 10px; }
  .project-person-row { display: flex; min-width: 0; min-height: 26px; align-items: center; gap: 7px; }
  .people-label { color: var(--ink-muted); font-size: 12px; }
  .project-person-row > .people-label { flex: 0 0 58px; }
  .people-avatar { display: inline-block; width: 26px; height: 26px; border-radius: 50%; object-fit: cover; background: var(--surface-tint); border: 1px solid var(--border-subtle); }
  .people-avatar.hidden { background: var(--ink-primary); }
  .people-name { min-width: 0; overflow: hidden; color: var(--ink-muted); font-size: 13px; text-overflow: ellipsis; white-space: nowrap; }
  .core-member-avatars { display: flex; flex-wrap: wrap; align-items: center; }
  .core-member-item { display: inline-flex; margin-left: -6px; }
  .sponsor-member-list { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
  .sponsor-member-item { display: inline-flex; align-items: center; gap: 5px; }
  .core-member-item:first-child { margin-left: 0; }
  .core-member-item .people-avatar { border: 2px solid var(--surface); }
  .core-member-more { margin-left: 5px; color: var(--ink-muted); font-size: 17px; line-height: 1; }
  .people-avatar-slot { display: inline-flex; }
  .owner-avatar { width: 22px; height: 22px; margin-right: 6px; border-radius: 50%; object-fit: cover; vertical-align: middle; background: var(--surface-tint); border: 1px solid var(--border-subtle); }
  .project-card-link { display: block; padding-top: 8px; border-top-left-radius: 0; color: inherit; text-decoration: none; }
  .project-card-link::before { display: none; }
  .project-card-link h2 { margin: 0 0 10px; padding-right: 0; overflow: hidden; font-size: 14px; line-height: 1.35; text-overflow: ellipsis; white-space: nowrap; }
  .project-card-tabs { position: absolute; top: -24px; left: 0; z-index: 2; display: flex; align-items: flex-end; gap: 0; }
  .project-card-tabs::after { position: absolute; right: 0; bottom: 0; left: 0; height: 1px; background: var(--border-default); content: ''; pointer-events: none; }
  .project-card-tab { display: inline-flex; align-items: center; justify-content: center; min-height: 24px; height: 24px; padding: 0 10px; border: 1px solid var(--border-default); border-bottom: 0; border-radius: var(--radius-sm) var(--radius-sm) 0 0; font-size: 12px; font-weight: 600; line-height: 1; white-space: nowrap; }
  .project-card-tab:first-child { border-top-left-radius: 0; }
  .project-card-tab + .project-card-tab { margin-left: -1px; }
  .project-card-tab.project-id-tab, .project-card-tab.project-level-tab, .project-card-tab.project-status { background: var(--surface); color: var(--ink-secondary); }
  .project-card-tab.project-id-tab { font-family: var(--font-mono); font-size: 11px; }
  .project-card-tab.project-level-tab .rank { margin-left: 6px; font-size: 14px; }
  .hall-toolbar { display: flex; flex-wrap: wrap; gap: 10px; margin: 18px 0 12px; }
  .hall-toolbar input { flex: 1 1 260px; min-width: 0; padding: 9px 12px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  .hall-sort { display: inline-flex; align-items: center; gap: 8px; color: var(--ink-secondary); font-size: 13px; }
  .hall-filters { display: grid; gap: 8px; margin-bottom: 8px; }
  .filter-row { display: flex; flex-wrap: wrap; gap: 6px; }
  .filter-row button { padding: 4px 12px; border: 1px solid var(--border-default); border-radius: 999px; background: transparent; color: var(--ink-secondary); font-size: 12px; cursor: pointer; transition: background-color var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out), color var(--t-fast) var(--ease-out); }
  .filter-row button:hover { background: var(--surface-tint); }
  .filter-row button.active { border-color: var(--accent); background: var(--accent-soft); color: var(--accent-deep); }
  .hall-count { color: var(--ink-subtle); font-size: 12px; margin: 0 0 16px; }
  .project-card-cover { display: block; width: 100%; height: 150px; object-fit: cover; border-radius: var(--radius-sm); margin-bottom: 12px; background: var(--surface-tint); }
  .project-detail-cover { display: block; width: 100%; max-height: 420px; object-fit: cover; border-radius: var(--radius-md); border: 1px solid var(--border-subtle); margin: 16px 0 8px; }
  .project-cover-placeholder {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    aspect-ratio: 16 / 9;
    color: rgba(190, 235, 211, 0.72);
    background:
      linear-gradient(135deg, transparent 49.7%, rgba(99, 224, 150, 0.09) 50%, transparent 50.3%),
      radial-gradient(circle at 72% 28%, rgba(99, 224, 150, 0.24), transparent 24%),
      linear-gradient(135deg, #102b1e, #07150d 68%);
  }
  .project-cover-placeholder::before,
  .project-cover-placeholder::after {
    position: absolute;
    width: 42%;
    aspect-ratio: 1;
    border: 1px solid rgba(99, 224, 150, 0.2);
    border-radius: 50%;
    content: '';
  }
  .project-cover-placeholder::after { width: 28%; border-color: rgba(190, 235, 211, 0.16); }
  .project-cover-placeholder span { z-index: 1; font-size: 12px; font-weight: 700; letter-spacing: 0.26em; }
  .project-card-cover.project-cover-placeholder { height: 150px; }
  .project-detail-cover.project-cover-placeholder { height: auto; max-height: none; }
  .project-card-link:hover h2 { color: var(--accent-deep); }
  .project-card h2 a { text-decoration: none; color: var(--ink-primary); transition: color var(--t-fast) var(--ease-out); }
  .project-card:hover h2 a { color: var(--accent-deep); }
  .project-card p { margin: 0 0 10px; color: var(--ink-muted); }
  .project-card p.project-owner { margin-bottom: 0; }
  .project-description { margin-top: 16px; max-width: 70ch; white-space: pre-wrap; color: var(--ink-secondary); }
  .project-detail-head { margin: 24px 0 32px; }
  .project-detail-head a { text-decoration: none; }
  .project-information { margin: 20px 0; }
  .project-information-heading { display: flex; align-items: center; justify-content: space-between; gap: 14px; margin-bottom: 10px; }
  .project-information h2 { margin: 0; font-size: 17px; }
  .project-version-picker { display: flex; align-items: center; gap: 8px; color: var(--ink-subtle); font-size: 12px; }
  .project-version-picker .select { width: min(230px, 55vw); }
  .project-version-message { margin: 0 0 8px; color: var(--ink-subtle); font-size: 12px; }
  .project-info-table-wrap { overflow: hidden; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface-elevated); }
  .project-info-table { width: 100%; border-collapse: collapse; table-layout: fixed; color: var(--ink-secondary); font-size: 13px; }
  .project-info-table th, .project-info-table td { padding: 11px 14px; border-bottom: 1px solid var(--border-subtle); text-align: left; vertical-align: top; overflow-wrap: anywhere; }
  .project-info-table tr:last-child th, .project-info-table tr:last-child td { border-bottom: 0; }
  .project-info-table th { width: 22%; color: var(--ink-muted); background: var(--surface-soft); font-weight: 600; }
  .project-info-table td { white-space: pre-wrap; }
  .project-info-table .info-secondary { color: var(--ink-subtle); }
  .project-info-table .info-tags { display: flex; flex-wrap: wrap; gap: 6px 16px; }
  .project-info-table .info-tags span { white-space: nowrap; }
  .project-detail-head h1 { margin: 8px 0 12px; letter-spacing: -0.025em; }
  .project-section { margin: 32px 0; }
  .project-section h2 { margin-bottom: 12px; }
  .project-stages { display: grid; gap: 10px; margin: 0; padding: 0; list-style: none; }
  .project-stages li { padding: 8px 0 8px 16px; border-left: 2px solid var(--border-default); }
  .project-stages li.current { border-color: var(--accent-bright); }
  .project-stages p { margin: 4px 0; color: var(--ink-muted); font-size: 13px; }
  .project-stage-state { color: var(--ink-subtle); font-size: 12px; }
  .management-row { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin: 10px 0; }
  .member-role-row { justify-content: space-between; }
  .member-role-row label { display: inline-flex; align-items: center; gap: 6px; }
  .relationship-roles { display: flex; flex-wrap: wrap; gap: 6px; color: var(--ink-muted); font-size: 11px; }
  .relationship-roles span { padding: 2px 7px; border: 1px solid var(--border-subtle); border-radius: 999px; }
  .relationship-map { max-width: 760px; padding: 16px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface-soft); }
  .relationship-node { position: relative; display: flex; min-width: 0; align-items: center; gap: 10px; padding: 10px 12px; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); background: var(--surface); }
  .relationship-root { width: fit-content; max-width: 100%; border-color: var(--border-default); }
  .relationship-root.connected::after { position: absolute; top: 100%; left: 29px; height: 24px; border-left: 1px solid var(--border-default); content: ''; }
  .relationship-avatar { display: inline-block; flex: 0 0 36px; width: 36px; height: 36px; border-radius: 50%; object-fit: cover; background: var(--surface-tint); border: 1px solid var(--border-subtle); }
  .relationship-avatar.hidden { background: var(--bg-canvas-deep); }
  .relationship-copy { display: grid; min-width: 0; gap: 3px; color: var(--ink-primary); overflow-wrap: anywhere; }
  .relationship-copy strong { font-size: 14px; }
  .relationship-role { color: var(--ink-muted); font-size: 12px; }
  .relationship-duty { color: var(--ink-muted); font-weight: 400; }
  .relationship-branches { position: relative; display: grid; gap: 10px; margin: 24px 0 0; padding: 0; list-style: none; }
  .relationship-branches::before { position: absolute; top: -24px; bottom: 28px; left: 29px; border-left: 1px solid var(--border-default); content: ''; }
  .relationship-branches li { position: relative; min-width: 0; padding-left: 48px; }
  .relationship-branches li::before { position: absolute; top: 50%; left: 29px; width: 19px; border-top: 1px solid var(--border-default); content: ''; }
  .relationship-empty { margin: 24px 0 0 48px; color: var(--ink-muted); font-size: 13px; }
  @media (max-width: 520px) { .relationship-map { padding: 12px; } }
  .public-skill-list { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr)); gap: 16px; margin: 0; padding: 0; list-style: none; }
  .public-skill { padding: 18px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); box-shadow: var(--shadow-xs); transition: transform var(--t-med) var(--ease-out), border-color var(--t-med) var(--ease-out), box-shadow var(--t-med) var(--ease-out); }
  .public-skill:hover { transform: translateY(-2px); border-color: var(--border-strong); box-shadow: var(--shadow-sm); }
  .public-skill-head { display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px; }
  .public-skill-images { display: grid; grid-template-columns: repeat(auto-fill, minmax(80px, 1fr)); gap: 8px; margin-top: 10px; }
  .public-skill-images img { display: block; width: 100%; height: 80px; object-fit: cover; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); }
  .public-skill-links { margin: 8px 0 0; padding-left: 16px; font-size: 12px; }
  .public-skill-links li { margin: 2px 0; overflow-wrap: anywhere; }
  .public-skill-links a { color: var(--accent-deep); }
  .public-skill p { margin: 6px 0; color: var(--ink-muted); font-size: 13px; white-space: pre-wrap; overflow-wrap: anywhere; }
  .public-skill-foot { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-top: 10px; }
  .meta { color: var(--ink-subtle); font-size: 12px; }
  .member-profile-heading { align-items: flex-start; gap: 20px; }
  .member-profile-back, .project-back-link { display: inline-flex; align-items: center; min-height: 40px; margin-bottom: 8px; padding: 0 14px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--accent-deep); font-size: 13px; font-weight: 600; text-decoration: none; transition: background-color var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out); }
  .member-profile-back:hover, .project-back-link:hover { background: var(--surface-tint); border-color: var(--border-strong); }
  .member-profile-back:focus-visible, .project-back-link:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
  .member-profile-copy { flex: 1; min-width: 0; }
  .member-name-titles { display: flex; flex-wrap: wrap; gap: 4px 10px; margin-bottom: 2px; }
  .member-name-title { font-size: 12px; font-weight: 700; line-height: 1.25; }
  .member-profile-copy h1 { margin: 0 0 8px; }
  .identity-code { display: inline-block; margin: 0 0 8px; color: var(--ink-subtle); font: 600 12px/1.4 var(--font-mono); letter-spacing: .04em; }
  .member-profile-copy > p { margin: 0; }
  .member-profile-copy .profile-badges { margin-top: 12px; }
  .relation-panel { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 18px; margin: 0 0 22px; padding: 14px 16px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); box-shadow: var(--shadow-xs); }
  .relation-counts { display: flex; flex-wrap: wrap; gap: 14px; color: var(--ink-muted); font-size: 12.5px; }
  .relation-counts strong { color: var(--accent-deep); font-family: var(--font-mono); }
  .relation-actions { display: flex; flex-wrap: wrap; gap: 6px; }
  .relation-actions button { padding: 5px 12px; border: 1px solid var(--border-default); border-radius: 999px; background: var(--surface-elevated); color: var(--ink-secondary); font-size: 12px; font-weight: 500; transition: background-color var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out); }
  .relation-actions button:hover:not(:disabled) { background: var(--surface-tint); border-color: var(--border-strong); }
  .relation-actions button.active { border-color: var(--accent); background: var(--surface-tint); color: var(--accent-deep); font-weight: 600; }
  .relation-current, .relation-hint, .relation-error { flex-basis: 100%; margin: 0; color: var(--ink-muted); font-size: 12px; }
  .relation-error { color: var(--danger); }
  .profile-tabs { display: flex; flex-wrap: wrap; gap: 6px; margin: 18px 0 22px; padding-bottom: 10px; border-bottom: 1px solid var(--border-subtle); }
  .profile-tabs button { border: 1px solid transparent; border-radius: var(--radius-sm); background: none; padding: 8px 14px; color: var(--ink-secondary); font-size: 13px; font-weight: 500; transition: background-color var(--t-fast) var(--ease-out), color var(--t-fast) var(--ease-out); }
  .profile-tabs button:hover { background: var(--surface-tint); color: var(--accent-deep); }
  .profile-tabs button.active { background: linear-gradient(135deg, var(--accent), var(--accent-deep)); color: #fff; box-shadow: var(--shadow-glow); }
  .profile-tabs button span { margin-left: 6px; opacity: 0.78; font-family: var(--font-mono); font-size: 11.5px; }
  .career-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(230px, 1fr)); gap: 14px; }
  .career-card { padding: 16px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); box-shadow: var(--shadow-xs); }
  .career-head { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
  .career-head h3 { margin: 0; font-size: 15px; }
  .career-head span { font-size: 12px; }
  .career-card p { margin: 6px 0; color: var(--ink-muted); font-size: 13px; font-family: var(--font-mono); }
  .career-card small { color: var(--ink-subtle); font-size: 12px; }
  .career-card .progress { height: 7px; margin: 10px 0 6px; border-radius: 999px; overflow: hidden; background: var(--surface-tint); }
  .career-card .progress span { display: block; height: 100%; border-radius: 999px; background: linear-gradient(90deg, var(--accent), var(--accent-bright)); }
  .milestones { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 8px; }
  .tab-empty { padding: 20px 0; color: var(--ink-subtle); }
  .home-shelf { margin: 38px 0; }
  .shelf-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
  .shelf-head h2 { margin: 0; font-size: 20px; font-weight: 700; letter-spacing: -0.02em; }
  .shelf-head a { color: var(--accent-deep); font-size: 13px; font-weight: 600; text-decoration: none; padding: 4px 8px; border-radius: var(--radius-sm); transition: background-color var(--t-fast) var(--ease-out), transform var(--t-fast) var(--ease-out); }
  .shelf-head a:hover { background: var(--surface-tint); transform: translateX(2px); }
  .home-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(236px, 1fr)); gap: 18px; }
  .yt-card {
    display: block;
    padding: 12px;
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md);
    background: var(--surface);
    color: inherit;
    text-decoration: none;
    box-shadow: var(--shadow-xs);
    transition: transform var(--t-med) var(--ease-out), border-color var(--t-med) var(--ease-out), box-shadow var(--t-med) var(--ease-out);
  }
  .yt-card:hover {
    transform: translateY(-3px);
    border-color: var(--border-strong);
    box-shadow: var(--shadow-sm);
  }
  /* shortcut: 缩略图为科技风占位图，项目封面（media_assets）上传链路落地后替换 */
  .yt-thumb {
    position: relative;
    display: block;
    aspect-ratio: 16 / 9;
    border-radius: var(--radius-sm);
    border: 1px solid rgba(15, 138, 95, 0.14);
    background:
      linear-gradient(to right, rgba(15, 138, 95, 0.08) 1px, transparent 1px),
      linear-gradient(to bottom, rgba(15, 138, 95, 0.08) 1px, transparent 1px),
      linear-gradient(135deg, #dff3e8 0%, #b5e1c9 100%);
    background-size: 18px 18px, 18px 18px, auto;
    overflow: hidden;
  }
  .yt-thumb.yt-dungeon {
    border-color: rgba(45, 118, 152, 0.16);
    background:
      linear-gradient(to right, rgba(45, 118, 152, 0.08) 1px, transparent 1px),
      linear-gradient(to bottom, rgba(45, 118, 152, 0.08) 1px, transparent 1px),
      linear-gradient(135deg, #ddf0f4 0%, #add7e3 100%);
    background-size: 18px 18px, 18px 18px, auto;
  }
  .yt-thumb.yt-boss {
    border-color: rgba(176, 82, 82, 0.16);
    background:
      linear-gradient(to right, rgba(176, 82, 82, 0.07) 1px, transparent 1px),
      linear-gradient(to bottom, rgba(176, 82, 82, 0.07) 1px, transparent 1px),
      linear-gradient(135deg, #f5e2e4 0%, #e5b7bd 100%);
    background-size: 18px 18px, 18px 18px, auto;
  }
  .yt-badge { position: absolute; top: 8px; right: 8px; }
  .yt-body { display: flex; gap: 10px; margin-top: 12px; }
  .yt-avatar { flex: none; width: 34px; height: 34px; border-radius: 50%; object-fit: cover; background: var(--surface-tint); border: 1px solid var(--border-subtle); }
  .yt-card h3 { margin: 0; font-size: 15px; line-height: 1.35; color: var(--ink-primary); display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
  .yt-meta { margin: 4px 0 0; color: var(--ink-muted); font-size: 12px; overflow-wrap: anywhere; }
  .engineer-grid { grid-template-columns: repeat(auto-fill, minmax(186px, 1fr)); }
  .engineer-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 22px 14px;
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md);
    background: var(--surface);
    color: inherit;
    text-decoration: none;
    text-align: center;
    box-shadow: var(--shadow-xs);
    transition: transform var(--t-med) var(--ease-out), border-color var(--t-med) var(--ease-out), box-shadow var(--t-med) var(--ease-out);
  }
  .engineer-card:hover {
    transform: translateY(-3px);
    border-color: var(--border-strong);
    box-shadow: var(--shadow-sm);
  }
  .engineer-avatar { width: 72px; height: 72px; border-radius: 50%; object-fit: cover; background: linear-gradient(135deg, #d7eee1, #b3dec6); border: 2px solid var(--surface-elevated); box-shadow: 0 0 0 2px var(--border-default); }
  .engineer-card h3 { margin: 12px 0 0; font-size: 15px; color: var(--ink-primary); }
  .like-button { display: inline-flex; align-items: center; gap: 5px; padding: 3px 10px; border: 1px solid var(--border-default); border-radius: 999px; background: transparent; color: var(--ink-secondary); font-size: 12px; cursor: pointer; transition: background-color var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out), color var(--t-fast) var(--ease-out); }
  .like-button:hover { background: var(--surface-tint); border-color: var(--border-strong); }
  .like-button.liked { color: var(--accent-deep); border-color: var(--accent); background: var(--accent-soft); }
  .like-button .thumb,
  .like-count .thumb { flex: none; }
  .like-sep { opacity: 0.45; }
  .like-number { font-variant-numeric: tabular-nums; }
  .like-count { display: inline-flex; align-items: center; gap: 5px; color: var(--ink-muted); font-size: 12px; }
  .recognized { display: inline-flex; align-items: center; gap: 4px; padding: 2px 9px; border: 1px solid transparent; border-radius: 999px; font-size: 11px; font-weight: 600; letter-spacing: 0.02em; }
  .recognized::before { content: '✦'; }
  @media (max-width: 600px) {
    .project-information-heading { align-items: flex-start; flex-wrap: wrap; }
    .project-version-picker { width: 100%; }
    .project-version-picker .select { flex: 1; width: auto; }
    .project-title-row { align-items: flex-start; flex-wrap: wrap; }
    .project-detail-actions { width: 100%; justify-content: flex-start; }
    .project-content-heading { align-items: flex-start; flex-direction: column; }
    .project-info-table th, .project-info-table td { padding: 9px 10px; }
    .project-info-table th { width: 32%; }
    .project-info-table .info-tags { display: grid; gap: 5px; }
    .public-hero { padding: 30px 22px; margin-bottom: 28px; }
    .hero-orb { width: 180px; height: 180px; right: -40px; top: -40px; }
    .timeline-preview { padding: 16px 12px; }
    .timeline-heading { align-items: flex-start; flex-direction: column; }
    .timeline-toolbar { align-self: flex-end; }
    .timeline-heading h3 { font-size: 18px; }
    .timeline-cycle-mode { gap: 4px; }
    .timeline-cycle-mode button { padding: 5px 6px; }
    .timeline-chart { min-width: 1500px; }
    .timeline-mobile-hint { display: block; }
    .timeline-demo-note { text-align: left; }
  }
  @media (prefers-reduced-motion: reduce) {
    .hero-orb, .hero-badge i { animation: none !important; }
  }

  /* Matrix theme for the existing homepage content. */
  .public-hero {
    min-height: 390px;
    padding: 72px 56px;
    background: linear-gradient(to right, #62ff9b0b 1px, transparent 1px),
      linear-gradient(to bottom, #62ff9b0b 1px, transparent 1px), #041008;
    background-size: 32px 32px;
  }
  .hero-orb {
    width: 280px; height: 280px; right: 10%; top: 50%;
    margin-top: -140px; border: 1px solid #4fa56d;
    box-shadow: none;
  }
  .hero-orb::before { content: ''; position: absolute; inset: -24px; border: 1px dashed #4fa56d70; border-radius: 50%; }
  .hero-orb span { border-color: #4fa56d99; }
  .hero-orb span:nth-child(2) { border: 1px solid #62ff9b; border-radius: 0; transform: rotate(45deg); background: #0a2515; box-shadow: none; }
  .hero-badge { background: #071b0e; color: var(--accent-bright); }
  .public-hero h1 { background: none; color: var(--ink-primary); }
  .hero-en { color: var(--accent-bright); }
  .hero-motto { color: var(--ink-secondary); }
  .hero-actions a:first-child, .hero-actions a:first-child:hover { background: #62e893; color: #031008; }
  .home-shelf { border-top: 1px solid var(--border-subtle); padding-top: 26px; }
  .yt-thumb, .yt-thumb.yt-dungeon, .yt-thumb.yt-boss {
    border-color: var(--border-default);
    background: linear-gradient(to right, #62ff9b10 1px, transparent 1px),
      linear-gradient(to bottom, #62ff9b10 1px, transparent 1px),
      #0b2013;
    background-size: 20px 20px, 20px 20px, auto;
  }
  .engineer-avatar { background: linear-gradient(135deg, #143c24, #07150d); }
  @media (max-width: 600px) {
    .public-hero { min-height: 0; padding: 32px 20px; margin-bottom: 28px; }
    .hero-orb { width: 130px; height: 130px; right: -55px; top: 22px; margin: 0; opacity: .25; }
    .hero-disclaimer { font-size: 14px; line-height: 1.6; overflow-wrap: anywhere; }
    .hero-actions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
    .hero-actions a:first-child { grid-column: 1 / -1; }
    .hero-actions a { padding-inline: 10px; text-align: center; }
    .home-grid, .engineer-grid { grid-template-columns: minmax(0, 1fr); }
    .yt-card h3 { display: block; overflow: visible; overflow-wrap: anywhere; }
    .shelf-head { flex-wrap: wrap; }
    .home-shelf { margin: 28px 0; padding-top: 20px; }
    .home-grid { gap: 12px; }
    .yt-body > div { min-width: 0; }
    .engineer-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .engineer-card { min-width: 0; padding: 16px 10px; }
    .engineer-card h3 { max-width: 100%; overflow-wrap: anywhere; }
  }
  @media (max-width: 320px) {
    .engineer-grid { grid-template-columns: minmax(0, 1fr); }
  }
</style>
