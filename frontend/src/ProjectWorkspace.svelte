<script>
  import { onMount, tick } from 'svelte';
  import { get } from 'svelte/store';
  import { t } from './i18n.js';
  import Select from './Select.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';
  import TaskPredecessors from './TaskPredecessors.svelte';
  import DeletedTasks from './DeletedTasks.svelte';
  import TaskChecklist from './TaskChecklist.svelte';
  import TaskComments from './TaskComments.svelte';
  import TaskAssignees from './TaskAssignees.svelte';
  export let projectId;
  export let token = '';
  export let view = 'board';

  const defaultStatuses = [['open', '待处理'], ['in_progress', '进行中'], ['submitted', '待审核'], ['completed', '已完成'], ['cancelled', '已取消']];
  let statuses = defaultStatuses;
  const borderColors = [['', '默认'], ['red', '红色'], ['orange', '橙色'], ['yellow', '黄色'], ['green', '绿色'], ['blue', '蓝色'], ['purple', '紫色']];
  let tasks = [], offset = 0, hasMore = false, loading = false, canWrite = false, canViewDetail = false, canManage = false, error = '', showDeleted = false;
  let editing = null, taskDialog, taskTitleInput, taskMode = 'detail', title = '', description = '', status = 'open', start = '', end = '', duration = '', saving = false, assignees = [], borderColor = '';
  let draggedId = '';
  let draggedColumn = '';
  let dropTargetId = '', dropPlacement = '', dropStatus = '';
  let taskPointer = null, suppressTaskClickId = '', suppressBarClickId = '', taskOrderAnnouncement = '';
  let ganttGesture = null;
  let loadedView = view;
  let hasPredecessors = false;
  function dateOffset(date, amount) {
    const value = new Date(`${date}T00:00:00Z`);
    if (!Number.isFinite(value.getTime())) return '';
    value.setUTCDate(value.getUTCDate() + amount);
    const result = value.toISOString();
    return /^\d{4}-/.test(result) ? result.slice(0, 10) : '';
  }
  $: validDuration = Number.isInteger(duration) && duration > 0 && duration <= 365000;
  $: previewStart = !start && end && validDuration ? dateOffset(end, 1 - duration) : '';
  $: previewEnd = !end && start && validDuration ? dateOffset(start, duration - 1) : '';
  $: previewDuration = start && end && end >= start ? Math.round((Date.parse(`${end}T00:00:00Z`) - Date.parse(`${start}T00:00:00Z`)) / 86400000) + 1 : 0;
  $: dated = tasks.filter((task) => task.start && task.end);
  $: chartDated = ganttGesture ? [...dated, { start: ganttGesture.start, end: ganttGesture.end }] : dated;
  $: minDate = chartDated.length ? Math.min(...chartDated.map((task) => Date.parse(task.start + 'T00:00:00Z'))) : 0;
  $: maxDate = chartDated.length ? Math.max(...chartDated.map((task) => Date.parse(task.end + 'T00:00:00Z'))) : 0;
  $: days = Math.max(1, Math.round((maxDate - minDate) / 86400000) + 1);
  $: ticks = chartDated.length ? Array.from({ length: Math.min(6, days) }, (_, index) => new Date(minDate + Math.round(index * (days - 1) / Math.max(1, Math.min(6, days) - 1)) * 86400000).toISOString().slice(0, 10)) : [];

  function orderedStatuses(keys) {
    const byKey = new Map(defaultStatuses.map((item) => [item[0], item]));
    const result = (keys || []).map((key) => byKey.get(key)).filter(Boolean);
    for (const item of defaultStatuses) if (!result.some(([key]) => key === item[0])) result.push(item);
    return result;
  }

  async function load(append = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks?view=${view}&offset=${append ? offset : 0}`, { headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!response.ok) throw new Error('任务加载失败。');
      const body = await response.json();
      tasks = append ? [...tasks, ...body.items] : body.items;
      statuses = orderedStatuses(body.boardStatusOrder);
      offset = body.nextOffset; hasMore = body.hasMore; canWrite = body.canWrite; canViewDetail = body.canViewDetail; canManage = body.canManage;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  async function openTask(task = null) {
    if (task && !canViewDetail) return;
    error = '';
    if (task) {
      try {
        const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(task.id)}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
        if (!response.ok) throw new Error('任务加载失败。');
        task = await response.json();
      } catch (err) { error = err.message; return; }
    }
    editing = task || {}; taskMode = task ? 'detail' : 'edit'; title = task?.title || ''; description = task?.description || ''; status = task?.status || 'open'; start = task?.start || ''; end = task?.end || ''; duration = ''; hasPredecessors = false; assignees = (task?.assignees || []).map((person) => person.id); borderColor = task?.borderColor || '';
    await tick();
    if (!taskDialog?.open) taskDialog?.showModal();
    if (taskMode === 'edit') taskTitleInput?.focus();
  }
  function closeTask() { taskDialog?.close(); }
  function resetTaskDialog() { editing = null; taskMode = 'detail'; hasPredecessors = false; }
  function beginTaskEdit() { taskMode = 'edit'; }
  function cancelTaskEdit() {
    if (!editing?.id) { closeTask(); return; }
    title = editing.title || ''; description = editing.description || ''; status = editing.status || 'open';
    start = editing.start || ''; end = editing.end || ''; duration = '';
    assignees = (editing.assignees || []).map((person) => person.id); borderColor = editing.borderColor || '';
    taskMode = 'detail';
  }
  function canMoveTask(task, direction, mode = view) {
    const group = mode === 'board' ? tasks.filter((item) => item.status === task.status) : tasks;
    const index = group.findIndex((item) => item.id === task.id);
    return index >= 0 && index + direction >= 0 && index + direction < group.length;
  }
  async function refreshSchedule() {
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(editing.id)}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('任务加载失败。');
      const task = await response.json();
      start = task.start || ''; end = task.end || ''; duration = ''; assignees = (task.assignees || []).map((person) => person.id); borderColor = task.borderColor || '';
      editing = { ...editing, start: task.start || '', end: task.end || '', assignees: task.assignees || [], borderColor: task.borderColor || '', revision: task.revision };
      await load();
    } catch (err) { error = err.message; }
  }
  async function save() {
    if (saving || !title.trim()) return;
    saving = true; error = '';
    try {
      const suffix = editing.id ? '/' + encodeURIComponent(editing.id) : '';
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks${suffix}`, { method: editing.id ? 'PATCH' : 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ title: title.trim(), description, status, start, end, revision: editing.revision, duration: duration === '' || duration == null ? null : duration, assignees, borderColor }) });
      if (response.status === 409) throw new Error('任务已被修改，请重新打开后再保存。');
      if (!response.ok) throw new Error('任务保存失败，请检查日期后重试。');
      closeTask();
      await load();
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  async function deleteTask() {
    if (saving || !editing?.id || !confirm(get(t)('删除任务？管理员可在 14 天内恢复。'))) return;
    saving = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(editing.id)}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token}` } });
      if (!response.ok) throw new Error('任务删除失败。');
      closeTask();
      await load();
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  function barStyle(task, gesture) {
    const startDate = gesture?.taskId === task.id ? gesture.start : task.start;
    const endDate = gesture?.taskId === task.id ? gesture.end : task.end;
    const left = Math.round((Date.parse(startDate + 'T00:00:00Z') - minDate) / 86400000);
    const width = Math.round((Date.parse(endDate + 'T00:00:00Z') - Date.parse(startDate + 'T00:00:00Z')) / 86400000) + 1;
    return `left:${left / days * 100}%;width:${width / days * 100}%`;
  }
  function beginGanttGesture(event, task, mode) {
    if (!canWrite || saving || !task.start || !task.end || (task.hasPredecessors && mode !== 'end')) return;
    suppressBarClickId = '';
    const track = event.currentTarget.closest('.track');
    const width = track?.getBoundingClientRect().width || 0;
    if (!width) return;
    event.currentTarget.setPointerCapture?.(event.pointerId);
    ganttGesture = { taskId: task.id, pointerId: event.pointerId, mode, startX: event.clientX, pixelsPerDay: width / days, originalStart: task.start, originalEnd: task.end, start: task.start, end: task.end, moved: false };
  }
  function updateGanttGesture(event) {
    if (!ganttGesture || event.pointerId !== ganttGesture.pointerId) return;
    const delta = Math.round((event.clientX - ganttGesture.startX) / ganttGesture.pixelsPerDay);
    let startDate = ganttGesture.originalStart;
    let endDate = ganttGesture.originalEnd;
    if (ganttGesture.mode === 'move') {
      startDate = dateOffset(startDate, delta);
      endDate = dateOffset(endDate, delta);
    } else if (ganttGesture.mode === 'start') {
      startDate = dateOffset(startDate, delta);
      if (startDate > endDate) startDate = endDate;
    } else {
      endDate = dateOffset(endDate, delta);
      if (endDate < startDate) endDate = startDate;
    }
    ganttGesture = { ...ganttGesture, start: startDate, end: endDate, moved: delta !== 0 };
  }
  async function saveSchedule(task, nextStart, nextEnd) {
    if (saving || (nextStart === task.start && nextEnd === task.end)) { ganttGesture = null; return; }
    saving = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(task.id)}/schedule`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ start: nextStart, end: nextEnd, revision: task.revision }) });
      if (response.status === 409) throw new Error('任务已被修改，请重新打开后再保存。');
      if (!response.ok) throw new Error('任务保存失败，请检查日期后重试。');
      await load();
    } catch (err) { const message = err.message; await load(); error = message; } finally { ganttGesture = null; saving = false; }
  }
  function finishGanttGesture(event) {
    if (!ganttGesture || event.pointerId !== ganttGesture.pointerId) return;
    const gesture = ganttGesture;
    const task = tasks.find((item) => item.id === gesture.taskId);
    if (task && gesture.moved) saveSchedule(task, gesture.start, gesture.end);
    else ganttGesture = null;
  }
  function cancelGanttGesture(event) {
    if (ganttGesture && event.pointerId === ganttGesture.pointerId) ganttGesture = null;
  }
  function nudgeGanttDate(event, task, mode) {
    if (!['ArrowLeft', 'ArrowRight'].includes(event.key)) return;
    event.preventDefault();
    const delta = event.key === 'ArrowLeft' ? -1 : 1;
    const startDate = mode === 'start' || mode === 'move' ? dateOffset(task.start, delta) : task.start;
    const endDate = mode === 'end' || mode === 'move' ? dateOffset(task.end, delta) : task.end;
    if (startDate <= endDate && endDate >= startDate) saveSchedule(task, startDate, endDate);
  }
  function orderedTasksAfterMove(task, targetId, placement, nextStatus, mode) {
    if (mode === 'gantt') {
      const ordered = tasks.filter((item) => item.id !== task.id);
      const targetIndex = targetId ? ordered.findIndex((item) => item.id === targetId) : ordered.length;
      ordered.splice(targetIndex < 0 ? ordered.length : targetIndex + (placement === 'after' ? 1 : 0), 0, task);
      return ordered;
    }
    const groups = new Map(statuses.map(([key]) => [key, tasks.filter((item) => item.status === key && item.id !== task.id)]));
    const destination = groups.get(nextStatus) || [];
    groups.set(nextStatus, destination);
    const targetIndex = targetId ? destination.findIndex((item) => item.id === targetId) : destination.length;
    destination.splice(targetIndex < 0 ? destination.length : targetIndex + (placement === 'after' ? 1 : 0), 0, { ...task, status: nextStatus });
    return statuses.flatMap(([key]) => groups.get(key) || []);
  }
  async function reorderTask(taskId, targetId, placement, status = '', mode = view) {
    const task = tasks.find((item) => item.id === taskId);
    if (!task || !canWrite || task.id === targetId || saving) return;
    const nextStatus = mode === 'board' ? status || task.status : '';
    const previous = tasks;
    tasks = orderedTasksAfterMove(task, targetId, placement, nextStatus, mode);
    saving = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(task.id)}/position`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ view: mode, targetId, placement, status: nextStatus }) });
      if (!response.ok) throw new Error('任务移动失败，请重试。');
      await load();
      taskOrderAnnouncement = '';
      await tick();
      taskOrderAnnouncement = '任务已移动';
    } catch (err) { const message = err.message; tasks = previous; await load(); error = message; } finally { saving = false; }
  }
  function autoScrollAt(clientX, clientY) {
    const edge = 64;
    if (clientY < edge) window.scrollBy(0, -16);
    else if (clientY > window.innerHeight - edge) window.scrollBy(0, 16);
    const scroller = document.querySelector(view === 'board' ? '.board' : '.gantt-scroll');
    if (!scroller) return;
    const rect = scroller.getBoundingClientRect();
    if (clientX < Math.max(rect.left, edge)) scroller.scrollLeft -= 16;
    else if (clientX > Math.min(rect.right, window.innerWidth - edge)) scroller.scrollLeft += 16;
  }
  function autoScrollDuringDrag(event) { if (draggedColumn || taskPointer?.active) autoScrollAt(event.clientX, event.clientY); }
  function beginTaskPointer(event, task) {
    if (!canWrite || saving || event.button !== 0) return;
    const target = event.target;
    if (view === 'gantt' && !target.closest('.gantt-reorder')) return;
    if (view === 'board' && event.pointerType === 'touch' && !target.closest('.task-drag-handle')) return;
    if (target.closest('button, a, input, textarea, select') && !target.closest('.task-open, .task-drag-handle, .gantt-reorder')) return;
    suppressTaskClickId = '';
    taskPointer = { taskId: task.id, pointerId: event.pointerId, startX: event.clientX, startY: event.clientY, active: false };
    event.currentTarget.setPointerCapture?.(event.pointerId);
  }
  function updateTaskPointer(event) {
    if (!taskPointer || event.pointerId !== taskPointer.pointerId) return;
    if (!taskPointer.active && Math.hypot(event.clientX - taskPointer.startX, event.clientY - taskPointer.startY) < 6) return;
    taskPointer = { ...taskPointer, active: true };
    draggedId = taskPointer.taskId;
    const element = document.elementFromPoint(event.clientX, event.clientY);
    const row = element?.closest(view === 'board' ? '.task[data-task-id]' : '.gantt-row[data-task-id]');
    const targetId = row?.dataset.taskId || '';
    const targetRect = row?.getBoundingClientRect();
    if (targetId === taskPointer.taskId) {
      dropTargetId = ''; dropPlacement = ''; dropStatus = '';
    } else if (targetId && targetRect) {
      dropTargetId = targetId;
      dropPlacement = event.clientY < targetRect.top + targetRect.height / 2 ? 'before' : 'after';
      dropStatus = view === 'board' ? row.closest('.column')?.dataset.status || '' : '';
    } else if (view === 'board' && element?.closest('.column')) {
      dropTargetId = '';
      dropPlacement = 'end';
      dropStatus = element.closest('.column').dataset.status || '';
    } else if (view === 'gantt' && element?.closest('.gantt')) {
      dropTargetId = '';
      dropPlacement = 'end';
      dropStatus = '';
    } else {
      dropTargetId = ''; dropPlacement = ''; dropStatus = '';
    }
    autoScrollAt(event.clientX, event.clientY);
  }
  function finishTaskPointer(event) {
    if (!taskPointer || event.pointerId !== taskPointer.pointerId) return;
    const pointer = taskPointer;
    taskPointer = null;
    if (!pointer.active) { draggedId = ''; dropTargetId = ''; dropPlacement = ''; dropStatus = ''; return; }
    suppressTaskClickId = pointer.taskId;
    const task = tasks.find((item) => item.id === pointer.taskId);
    const targetId = dropTargetId, placement = dropPlacement, targetStatus = dropStatus;
    draggedId = ''; dropTargetId = ''; dropPlacement = ''; dropStatus = '';
    if (task && placement && (view === 'gantt' || targetStatus)) {
      reorderTask(task.id, targetId, placement, targetStatus || task.status, view);
    } else {
      draggedId = ''; dropTargetId = ''; dropPlacement = ''; dropStatus = '';
    }
  }
  function cancelTaskPointer(event) {
    if (taskPointer && event.pointerId === taskPointer.pointerId) {
      taskPointer = null; draggedId = ''; dropTargetId = ''; dropPlacement = ''; dropStatus = '';
    }
  }
  function handleTaskClick(event, task) {
    if (suppressTaskClickId === task.id) { suppressTaskClickId = ''; event.preventDefault(); return; }
    openTask(task);
  }
  function handleBarClick(event, task) {
    if (suppressBarClickId === task.id) { suppressBarClickId = ''; event.preventDefault(); return; }
    openTask(task);
  }
  function finishGanttGestureAndClick(event) {
    if (ganttGesture?.pointerId === event.pointerId && ganttGesture.mode === 'move' && ganttGesture.moved) {
      const taskId = ganttGesture.taskId;
      suppressBarClickId = taskId;
      setTimeout(() => { if (suppressBarClickId === taskId) suppressBarClickId = ''; }, 0);
    }
    finishGanttGesture(event);
  }
  function handleGlobalPointerMove(event) { updateGanttGesture(event); updateTaskPointer(event); }
  function handleGlobalPointerUp(event) { finishGanttGestureAndClick(event); finishTaskPointer(event); }
  function handleGlobalPointerCancel(event) { cancelGanttGesture(event); cancelTaskPointer(event); }
  function moveRelative(task, direction, mode = view) {
    const group = mode === 'board' ? tasks.filter((item) => item.status === task.status) : tasks;
    const index = group.findIndex((item) => item.id === task.id);
    const target = group[index + direction];
    if (!target) return;
    reorderTask(task.id, target.id, direction < 0 ? 'before' : 'after', mode === 'board' ? task.status : '', mode);
  }
  async function saveColumnOrder(next) {
    if (!canWrite || saving) return;
    const previous = statuses;
    statuses = next;
    saving = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/board-columns/order`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ order: next.map(([key]) => key) }) });
      if (!response.ok) throw new Error('任务移动失败，请重试。');
      const result = await response.json();
      statuses = orderedStatuses(result.order);
    } catch (err) { statuses = previous; error = err.message; }
    finally { saving = false; }
  }
  function moveColumn(statusKey, direction) {
    if (saving) return;
    const next = [...statuses];
    const index = next.findIndex(([key]) => key === statusKey);
    const target = index + direction;
    if (index < 0 || target < 0 || target >= next.length) return;
    [next[index], next[target]] = [next[target], next[index]];
    saveColumnOrder(next);
  }
  function dropOnColumn(event, statusKey) {
    event.stopPropagation();
    if (!draggedColumn || draggedColumn === statusKey) return;
    const next = [...statuses];
    const source = next.splice(next.findIndex(([key]) => key === draggedColumn), 1)[0];
    const target = next.findIndex(([key]) => key === statusKey);
    const placement = event.clientX < event.currentTarget.getBoundingClientRect().left + event.currentTarget.offsetWidth / 2 ? 0 : 1;
    next.splice(target + placement, 0, source);
    draggedColumn = '';
    saveColumnOrder(next);
  }
  function clearDrag() { draggedId = ''; draggedColumn = ''; dropTargetId = ''; dropPlacement = ''; dropStatus = ''; taskPointer = null; }
  onMount(() => load());
  $: if (view !== loadedView) { loadedView = view; load(); }
</script>

<svelte:window on:dragover={autoScrollDuringDrag} on:pointermove={handleGlobalPointerMove} on:pointerup={handleGlobalPointerUp} on:pointercancel={handleGlobalPointerCancel} />

<section class="workspace project-panel" aria-label={$t('项目工作区')}>
  <header class="workspace-heading"><h2>{$t('任务与进度')}</h2><div class="actions">{#if canManage}<button type="button" class="secondary" on:click={() => showDeleted = !showDeleted}>{$t('已删除任务')}</button>{/if}{#if canWrite}<button class="primary" type="button" on:click={() => openTask()}>{$t('新建任务')}</button>{/if}</div></header>
  {#if showDeleted && canManage}<DeletedTasks {projectId} {token} on:restored={() => load()} />{/if}
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{#if !tasks.length && !editing}<button type="button" class="secondary" on:click={() => load()}>{$t('重试')}</button>{/if}{/if}
  <p class="sr-only" role="status" aria-live="polite">{$t(taskOrderAnnouncement)}</p>
  {#if editing}
    <dialog class="task-dialog" bind:this={taskDialog} aria-labelledby="task-dialog-title" on:cancel|preventDefault={closeTask} on:close={resetTaskDialog}>
      <header><h2 id="task-dialog-title">{taskMode === 'detail' ? title : editing.id ? title : $t('新建任务')}</h2><button class="secondary dialog-close" type="button" on:click={closeTask}>{$t('关闭')}</button></header>
      <div class="task-dialog-scroll">
        {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
        {#if taskMode === 'detail'}
          <section class="task-details" aria-label={$t('任务详情')}>
            <p class="task-summary">{description || $t('未填写')}</p>
            <dl><div><dt>{$t('状态')}</dt><dd>{$t(statuses.find(([key]) => key === status)?.[1])}</dd></div><div><dt>{$t('开始日期')}</dt><dd>{start || $t('未排期')}</dd></div><div><dt>{$t('结束日期')}</dt><dd>{end || $t('未排期')}</dd></div></dl>
            {#if editing.assignees?.length}<div class="detail-assignees"><strong>{$t('负责人')}</strong><div>{#each editing.assignees as person (person.id)}<span>{person.name}</span>{/each}</div></div>{/if}
            <div class="dialog-actions">
              {#if canWrite}<button class="primary" type="button" on:click={beginTaskEdit}>{$t('编辑')}</button>{#if canMoveTask(editing, -1)}<button class="secondary" type="button" disabled={saving} on:click={() => moveRelative(editing, -1)}>{$t('向上移动')}</button>{/if}{#if canMoveTask(editing, 1)}<button class="secondary" type="button" disabled={saving} on:click={() => moveRelative(editing, 1)}>{$t('向下移动')}</button>{/if}{/if}
            </div>
          </section>
        {:else}
          <form class="task-form" on:submit|preventDefault={save}>
            <label>{$t('任务名称')}<input bind:this={taskTitleInput} bind:value={title} maxlength="160" required /></label>
            <label>{$t('任务说明')}<textarea bind:value={description} maxlength="20000" rows="3"></textarea></label>
            <div class="fields"><div><span>{$t('状态')}</span><Select bind:value={status} ariaLabel={$t('状态')} options={statuses.map(([value, label]) => ({ value, label: $t(label) }))} /></div><div><span>{$t('任务边框色')}</span><Select bind:value={borderColor} ariaLabel={$t('任务边框色')} options={borderColors.map(([value, label]) => ({ value, label: $t(label) }))} /></div><label>{$t('开始日期')}<input type="date" bind:value={start} disabled={hasPredecessors} /></label><label>{$t('结束日期')}<input type="date" bind:value={end} min={start || undefined} /></label><label>{$t('工期（天）')}<input type="number" min="1" max="365000" step="1" bind:value={duration} /></label></div>
            <TaskAssignees {projectId} {token} bind:value={assignees} />
            {#if previewStart}<p>{$t('预计开始日期')}：{previewStart}</p>{/if}
            {#if previewEnd}<p>{$t('预计结束日期')}：{previewEnd}</p>{/if}
            {#if previewDuration && (duration === '' || duration == null)}<p>{$t('工期（天）')}：{previewDuration}</p>{/if}
            <div class="dialog-actions"><button class="primary" type="submit" disabled={saving}>{$t('保存')}</button>{#if editing.id}<button class="secondary" type="button" disabled={saving} on:click={deleteTask}>{$t('删除任务')}</button>{/if}<button class="secondary" type="button" disabled={saving} on:click={cancelTaskEdit}>{$t('取消')}</button></div>
          </form>
        {/if}
        {#if editing.id}{#key editing.id}<TaskPredecessors {projectId} taskId={editing.id} {token} {canWrite} on:change={(event) => hasPredecessors = event.detail.hasPredecessors} on:updated={refreshSchedule} />{/key}{/if}
        {#if editing.id}{#key editing.id}<TaskChecklist {projectId} taskId={editing.id} {token} {canWrite} on:updated={() => load()} />{/key}{/if}
        {#if editing.id}{#key editing.id}<TaskComments {projectId} taskId={editing.id} {token} {canWrite} on:updated={() => load()} />{/key}{/if}
      </div>
    </dialog>
  {/if}
  {#if !tasks.length && !loading && !error}<p class="empty">{$t('暂无任务。')}</p>{/if}
  {#if view === 'board'}
    <div class="board">{#each statuses as [key, label], index (key)}<section class="column" class:drop-column={draggedColumn && draggedColumn !== key} class:drop-task-column={dropStatus === key && !!draggedId} data-status={key} aria-label={$t(label)} on:dragover|preventDefault on:drop|preventDefault={(event) => dropOnColumn(event, key)}><h3 draggable={canWrite} on:dragstart={() => draggedColumn = key} on:dragend={clearDrag}><span>{$t(label)}</span><span class="column-actions">{tasks.filter((task) => task.status === key).length}{#if canWrite}<button type="button" aria-label={`${$t('向上移动')} · ${$t(label)}`} title={$t('向上移动')} disabled={saving || index === 0} on:click={() => moveColumn(key, -1)}>↑</button><button type="button" aria-label={`${$t('向下移动')} · ${$t(label)}`} title={$t('向下移动')} disabled={saving || index === statuses.length - 1} on:click={() => moveColumn(key, 1)}>↓</button>{/if}</span></h3>{#each tasks.filter((task) => task.status === key) as task (task.id)}<article class="task" class:dragging={draggedId === task.id} class:overdue={task.overdue} class:edge-red={task.borderColor === 'red'} class:edge-orange={task.borderColor === 'orange'} class:edge-yellow={task.borderColor === 'yellow'} class:edge-green={task.borderColor === 'green'} class:edge-blue={task.borderColor === 'blue'} class:edge-purple={task.borderColor === 'purple'} class:drop-before={dropTargetId === task.id && dropPlacement === 'before'} class:drop-after={dropTargetId === task.id && dropPlacement === 'after'} data-task-id={task.id} on:pointerdown={(event) => beginTaskPointer(event, task)}><button class="task-open" type="button" aria-label={`${$t('查看任务')} · ${task.title}`} disabled={!canViewDetail} on:click={(event) => handleTaskClick(event, task)}><strong>{task.title}</strong>{#if task.description}<span class="task-description">{task.description}</span>{/if}{#if task.overdue}<span class="late">{$t('超期未完成')}</span>{/if}{#if task.start || task.end}<span class="task-date">{task.start || '—'} → {task.end || '—'}</span>{/if}{#if task.checklistTotal}<span>{$t('任务清单')} {task.checklistDone}/{task.checklistTotal}</span>{/if}{#if task.commentCount}<span>{$t('评论')} {task.commentCount}</span>{/if}</button><footer>{#if canWrite}<button class="task-drag-handle" type="button" aria-label={$t('查看任务')} title={$t('拖动任务')} on:click={(event) => handleTaskClick(event, task)}><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="5" cy="4" r="1" fill="currentColor"/><circle cx="11" cy="4" r="1" fill="currentColor"/><circle cx="5" cy="8" r="1" fill="currentColor"/><circle cx="11" cy="8" r="1" fill="currentColor"/><circle cx="5" cy="12" r="1" fill="currentColor"/><circle cx="11" cy="12" r="1" fill="currentColor"/></svg></button>{/if}<span class="assignee-avatars">{#each task.assignees || [] as person (person.id)}{#if person.avatarUrl}<img src={person.avatarUrl} alt={person.name} title={person.name} loading="lazy" />{:else}<span class="avatar" title={person.name} aria-label={person.name}></span>{/if}{/each}</span></footer></article>{/each}</section>{/each}</div>
  {:else if view === 'gantt' && tasks.length}
    <div class="gantt-scroll"><div class="gantt"><div class="gantt-head"><span>{$t('任务名称')}</span><div>{#each ticks as tick}<time>{tick}</time>{/each}</div></div>{#each tasks as task (task.id)}<div class="gantt-row" class:dragging={draggedId === task.id} class:drop-before={dropTargetId === task.id && dropPlacement === 'before'} class:drop-after={dropTargetId === task.id && dropPlacement === 'after'} data-task-id={task.id} on:pointerdown={(event) => beginTaskPointer(event, task)}><span class="gantt-name">{#if canWrite}<button class="gantt-reorder" type="button" aria-label={$t('查看任务')} title={$t('拖动任务')} on:click={(event) => handleTaskClick(event, task)} on:keydown={(event) => { if (event.key === 'ArrowUp') { event.preventDefault(); moveRelative(task, -1, 'gantt'); } if (event.key === 'ArrowDown') { event.preventDefault(); moveRelative(task, 1, 'gantt'); } }}><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="5" cy="4" r="1" fill="currentColor"/><circle cx="11" cy="4" r="1" fill="currentColor"/><circle cx="5" cy="8" r="1" fill="currentColor"/><circle cx="11" cy="8" r="1" fill="currentColor"/><circle cx="5" cy="12" r="1" fill="currentColor"/><circle cx="11" cy="12" r="1" fill="currentColor"/></svg></button>{/if}<button class="gantt-open" type="button" disabled={!canViewDetail} on:click={() => openTask(task)}>{task.title}</button></span><div class="track" role="group" aria-label={`${task.title} · ${task.start || $t('未排期')} — ${task.end || $t('未排期')} · ${$t(statuses.find(([key]) => key === task.status)?.[1])}`}>{#if task.start && task.end}<span class="bar" class:done={task.status === 'completed'} class:status-open={task.status === 'open'} class:status-progress={task.status === 'in_progress'} class:status-submitted={task.status === 'submitted'} class:overdue={task.overdue} class:cancelled={task.status === 'cancelled'} style={barStyle(task, ganttGesture)}>{#if ganttGesture?.taskId === task.id}<output class="gantt-preview" aria-live="polite">{ganttGesture.start} → {ganttGesture.end}</output>{/if}{#if canWrite && !task.hasPredecessors}<button class="bar-control bar-start" type="button" aria-label={$t('调整开始日期')} on:pointerdown|preventDefault|stopPropagation={(event) => beginGanttGesture(event, task, 'start')} on:keydown={(event) => nudgeGanttDate(event, task, 'start')}></button><button class="bar-control bar-move" type="button" aria-label={$t('平移任务日期')} on:pointerdown|preventDefault|stopPropagation={(event) => beginGanttGesture(event, task, 'move')} on:keydown={(event) => nudgeGanttDate(event, task, 'move')} on:click={(event) => handleBarClick(event, task)}></button>{:else if canViewDetail}<button class="bar-control bar-open" type="button" aria-label={$t('查看任务')} on:click={() => openTask(task)}></button>{/if}{#if canWrite}<button class="bar-control bar-end" type="button" aria-label={$t('调整结束日期')} on:pointerdown|preventDefault|stopPropagation={(event) => beginGanttGesture(event, task, 'end')} on:keydown={(event) => nudgeGanttDate(event, task, 'end')}></button>{/if}</span>{:else if canWrite}<button type="button" class="unscheduled" on:click={() => openTask(task)}>{$t('设置日期')}</button>{:else}<span class="unscheduled-label">{$t('未排期')}</span>{/if}</div></div>{/each}</div></div>
  {/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}
</section>

<style>
  .workspace { margin:28px 0; }
  .workspace-heading, .actions, .dialog-actions { display:flex; justify-content:space-between; align-items:center; gap:12px; flex-wrap:wrap; }
  h2,h3,p { margin:0; } .workspace-heading { margin-bottom:22px; } .workspace-heading h2 { font-size:24px; }
  .board { display:grid; grid-auto-columns:minmax(230px, 1fr); grid-auto-flow:column; gap:14px; overflow-x:auto; align-items:start; padding:4px; }
  .column { min-height:130px; padding:14px; border:1px solid var(--border-subtle); border-radius:var(--radius-md); background:var(--surface-soft); }
  .column.drop-column, .column.drop-task-column { outline:2px dashed var(--accent); outline-offset:2px; }
  .column h3 { display:flex; justify-content:space-between; align-items:center; margin:0 0 14px; font-size:14px; cursor:grab; touch-action:pan-y; }
  .column h3:active { cursor:grabbing; } .column h3:focus-visible { outline:2px solid var(--accent); outline-offset:3px; }
  .column h3 > span:first-child { color:var(--ink-primary); font-weight:650; } .column-actions { display:flex; align-items:center; gap:6px; color:var(--ink-muted); }
  .column-actions button { display:grid; place-items:center; min-width:32px; min-height:32px; padding:2px 6px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); background:var(--surface); color:var(--ink-secondary); cursor:pointer; }
  .task { position:relative; display:grid; gap:10px; margin-top:10px; padding:12px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); background:var(--surface-elevated); box-shadow:var(--shadow-xs); transition:opacity var(--t-fast) var(--ease-out), border-color var(--t-fast) var(--ease-out), box-shadow var(--t-fast) var(--ease-out); }
  .task:hover { border-color:var(--border-strong); box-shadow:var(--shadow-sm); } .task.dragging { opacity:.48; }
  .task.drop-before::before, .task.drop-after::after { position:absolute; z-index:2; left:3px; right:3px; height:3px; border-radius:2px; background:var(--accent-bright); content:''; pointer-events:none; }
  .task.drop-before::before { top:-6px; } .task.drop-after::after { bottom:-6px; }
  .task.overdue { background:var(--warn-bg); } .task.edge-red { border-color:#c43b3b; } .task.edge-orange { border-color:#d26a28; } .task.edge-yellow { border-color:#a78300; } .task.edge-green { border-color:#168553; } .task.edge-blue { border-color:#2476ad; } .task.edge-purple { border-color:#8057aa; }
  .task-open { display:grid; width:100%; gap:8px; padding:0; border:0; background:transparent; color:var(--ink-primary); text-align:left; }
  .task-open:disabled { cursor:default; opacity:1; } .task-open strong { font-size:14px; line-height:1.4; overflow-wrap:anywhere; }
  .task-description { color:var(--ink-muted); font-size:13px; overflow-wrap:anywhere; } .task-open > span:not(.late) { color:var(--ink-secondary); font-size:12px; }
  .task .late { color:var(--warn-ink); font-size:12px; font-weight:700; }
  .task footer { display:flex; justify-content:space-between; align-items:center; gap:8px; }
  .task-drag-handle, .gantt-reorder { display:grid; place-items:center; flex:none; width:36px; height:36px; padding:8px; border:1px solid transparent; border-radius:var(--radius-sm); background:transparent; color:var(--ink-muted); cursor:grab; touch-action:none; }
  .task-drag-handle:hover, .gantt-reorder:hover { border-color:var(--border-default); background:var(--surface-tint); color:var(--ink-primary); }
  .task-drag-handle:active, .gantt-reorder:active { cursor:grabbing; } .task-drag-handle svg, .gantt-reorder svg { width:18px; height:18px; }
  .assignee-avatars { display:flex; justify-content:flex-end; } .assignee-avatars img,.assignee-avatars .avatar { width:26px; height:26px; margin-left:-6px; border:2px solid var(--surface); border-radius:50%; object-fit:cover; background:var(--surface-tint); }
  .task-dialog { width:min(760px,calc(100vw - 24px)); max-width:760px; max-height:min(88dvh,900px); padding:0; border:1px solid var(--border-default); border-radius:var(--radius-lg); background:var(--surface); color:var(--ink-primary); box-shadow:var(--shadow-md); }
  .task-dialog::backdrop { background:rgba(2,12,7,.62); backdrop-filter:blur(3px); }
  .task-dialog > header { position:sticky; top:0; z-index:2; display:flex; justify-content:space-between; align-items:center; gap:16px; padding:18px 22px; border-bottom:1px solid var(--border-subtle); background:var(--surface); }
  .task-dialog > header h2 { min-width:0; font-size:20px; overflow-wrap:anywhere; } .dialog-close { width:auto; flex:none; min-height:38px; }
  .task-dialog-scroll { display:grid; gap:18px; max-height:calc(min(88dvh,900px) - 72px); overflow:auto; padding:20px 22px 24px; }
  .task-details { display:grid; gap:18px; } .task-summary { color:var(--ink-secondary); white-space:pre-wrap; overflow-wrap:anywhere; }
  .task-details dl { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:12px; margin:0; }
  .task-details dl > div { padding:12px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); background:var(--surface-soft); }
  .task-details dt { color:var(--ink-muted); font-size:12px; } .task-details dd { margin:4px 0 0; font-weight:600; overflow-wrap:anywhere; }
  .detail-assignees { display:grid; gap:8px; } .detail-assignees > div { display:flex; flex-wrap:wrap; gap:8px; } .detail-assignees span { padding:4px 9px; border-radius:999px; background:var(--surface-tint); color:var(--ink-secondary); font-size:13px; } .dialog-actions { justify-content:flex-start; }
  .task-form { display:grid; gap:14px; padding:0 0 18px; border-bottom:1px solid var(--border-subtle); }
  .task-form label, .task-form .fields > div { display:grid; gap:6px; font-size:13px; }
  .task-form input, .task-form textarea { width:100%; min-height:44px; padding:10px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-primary); font:inherit; }
  .task-form textarea { resize:vertical; } .fields { display:grid; grid-template-columns:repeat(auto-fit,minmax(160px,1fr)); gap:12px; }
  .gantt-scroll { overflow-x:auto; } .gantt { min-width:760px; } .gantt-head,.gantt-row { display:grid; grid-template-columns:minmax(240px,280px) minmax(0,1fr); gap:16px; align-items:center; min-height:64px; padding:8px 4px; border-bottom:1px solid var(--border-subtle); }
  .gantt-row { transition:background-color var(--t-fast) var(--ease-out), opacity var(--t-fast) var(--ease-out); } .gantt-row:hover { background:var(--surface-soft); } .gantt-row.dragging { opacity:.48; }
  .gantt-row.drop-before { box-shadow:inset 0 2px var(--accent-bright); } .gantt-row.drop-after { box-shadow:inset 0 -2px var(--accent-bright); }
  .gantt-head { min-height:42px; color:var(--ink-muted); font-size:12px; } .gantt-head div { display:flex; justify-content:space-between; gap:8px; } .gantt-head time { white-space:nowrap; font-variant-numeric:tabular-nums; }
  .gantt-name { display:flex; min-width:0; align-items:center; gap:6px; } .gantt-name > button { overflow:hidden; text-align:left; text-overflow:ellipsis; white-space:nowrap; }
  .gantt-open { flex:1; min-width:0; padding:8px 4px; border:0; background:transparent; color:var(--ink-primary); font-weight:600; }
  .track { position:relative; height:40px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); background:var(--surface-soft); }
  .bar { position:absolute; top:6px; height:26px; min-width:14px; border:1px solid color-mix(in srgb,var(--ink-primary) 15%,transparent); border-radius:7px; background:var(--accent); box-shadow:0 2px 5px color-mix(in srgb,var(--ink-primary) 18%,transparent); transition:filter var(--t-fast) var(--ease-out); }
  .bar.status-progress { background:#2582bd; } .bar.status-submitted { background:#7654a4; } .bar.done { background:#47845d; } .bar.overdue { background:#b98218; } .bar.cancelled { background:var(--ink-muted); }
  .bar-control { position:absolute; top:-1px; z-index:1; height:26px; padding:0; border:0; border-radius:6px; background:transparent; touch-action:none; }
  .bar-start,.bar-end { width:14px; cursor:ew-resize; } .bar-start { left:0; } .bar-end { right:0; }
  .bar-start::after,.bar-end::after { position:absolute; top:5px; left:5px; width:3px; height:14px; border-radius:2px; background:rgba(255,255,255,.6); content:''; opacity:.45; }
  .bar-end::after { left:auto; right:5px; } .bar-start:hover::after,.bar-end:hover::after,.bar-start:focus-visible::after,.bar-end:focus-visible::after { opacity:1; }
  .bar-move,.bar-open { left:14px; right:14px; cursor:grab; } .bar-move:active { cursor:grabbing; }
  .bar:hover { filter:brightness(1.08); } .bar-control:focus-visible { outline:2px solid var(--ink-primary); outline-offset:2px; }
  .gantt-preview { position:absolute; top:-25px; right:0; z-index:2; padding:2px 7px; border:1px solid var(--border-default); border-radius:4px; background:var(--surface-elevated); color:var(--ink-primary); box-shadow:var(--shadow-xs); font-size:11px; font-variant-numeric:tabular-nums; white-space:nowrap; pointer-events:none; }
  .unscheduled,.unscheduled-label { position:absolute; top:5px; padding:4px 9px; border:1px dashed var(--border-default) !important; border-radius:var(--radius-sm); color:var(--ink-secondary) !important; background:var(--surface-elevated) !important; font-size:12px; }
  .unscheduled { cursor:pointer; } .empty { padding:16px 0; color:var(--ink-muted); }
  @media (max-width:700px) { .workspace { padding:16px; } .board { grid-auto-columns:minmax(240px,85vw); } .task-details dl { grid-template-columns:1fr; } .task-dialog > header { padding:14px 16px; } .task-dialog-scroll { padding:16px; } .gantt { min-width:680px; } }
  @media (prefers-reduced-motion:reduce) { .task,.gantt-row,.bar { transition:none; } }
</style>
