<script>
  import { onMount } from 'svelte';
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
  let editing = null, title = '', description = '', status = 'open', start = '', end = '', duration = '', saving = false, assignees = [], borderColor = '';
  let draggedId = '';
  let draggedColumn = '';
  let dropTargetId = '', dropPlacement = '', dropStatus = '';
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
  $: minDate = dated.length ? Math.min(...dated.map((task) => Date.parse(task.start + 'T00:00:00Z'))) : 0;
  $: maxDate = dated.length ? Math.max(...dated.map((task) => Date.parse(task.end + 'T00:00:00Z'))) : 0;
  $: days = Math.max(1, Math.round((maxDate - minDate) / 86400000) + 1);
  $: ticks = dated.length ? Array.from({ length: Math.min(6, days) }, (_, index) => new Date(minDate + Math.round(index * (days - 1) / Math.max(1, Math.min(6, days) - 1)) * 86400000).toISOString().slice(0, 10)) : [];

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
  async function edit(task = null) {
    if (task) {
      try {
        const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(task.id)}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
        if (!response.ok) throw new Error('任务加载失败。');
        task = await response.json();
      } catch (err) { error = err.message; return; }
    }
    editing = task || {}; title = task?.title || ''; description = task?.description || ''; status = task?.status || 'open'; start = task?.start || ''; end = task?.end || ''; duration = ''; hasPredecessors = false; assignees = (task?.assignees || []).map((person) => person.id); borderColor = task?.borderColor || '';
  }
  async function refreshSchedule() {
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(editing.id)}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('任务加载失败。');
      const task = await response.json();
      start = task.start || ''; end = task.end || ''; duration = ''; assignees = (task.assignees || []).map((person) => person.id); borderColor = task.borderColor || '';
      if (task.title === editing.title && task.description === editing.description && task.status === editing.status) editing = { ...editing, revision: task.revision };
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
      editing = null;
      await load();
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  async function deleteTask() {
    if (saving || !editing?.id || !confirm(get(t)('删除任务？管理员可在 14 天内恢复。'))) return;
    saving = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(editing.id)}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token}` } });
      if (!response.ok) throw new Error('任务删除失败。');
      editing = null;
      await load();
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  function barStyle(task) {
    const startDate = ganttGesture?.taskId === task.id ? ganttGesture.start : task.start;
    const endDate = ganttGesture?.taskId === task.id ? ganttGesture.end : task.end;
    const left = Math.round((Date.parse(startDate + 'T00:00:00Z') - minDate) / 86400000);
    const width = Math.round((Date.parse(endDate + 'T00:00:00Z') - Date.parse(startDate + 'T00:00:00Z')) / 86400000) + 1;
    return `left:${left / days * 100}%;width:${width / days * 100}%`;
  }
  function beginGanttGesture(event, task, mode) {
    if (!canWrite || saving || !task.start || !task.end || (task.hasPredecessors && mode !== 'end')) return;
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
    if (saving || (nextStart === task.start && nextEnd === task.end)) return;
    saving = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(task.id)}/schedule`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ start: nextStart, end: nextEnd, revision: task.revision }) });
      if (response.status === 409) throw new Error('任务已被修改，请重新打开后再保存。');
      if (!response.ok) throw new Error('任务保存失败，请检查日期后重试。');
      await load();
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  function finishGanttGesture(event) {
    if (!ganttGesture || event.pointerId !== ganttGesture.pointerId) return;
    const gesture = ganttGesture;
    const task = tasks.find((item) => item.id === gesture.taskId);
    ganttGesture = null;
    if (task && gesture.moved) saveSchedule(task, gesture.start, gesture.end);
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
  async function reorderTask(targetId, placement, status = '') {
    const task = tasks.find((item) => item.id === draggedId);
    if (!task || !canWrite || task.id === targetId || saving) return;
    saving = true; error = '';
    clearDrag();
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(task.id)}/position`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ view, targetId, placement, status }) });
      if (!response.ok) throw new Error('任务移动失败，请重试。');
      await load();
    } catch (err) { error = err.message; } finally { saving = false; }
    clearDrag();
  }
  function clearDrag() { draggedId = ''; draggedColumn = ''; dropTargetId = ''; dropPlacement = ''; dropStatus = ''; }
  function autoScrollDuringDrag(event) {
    if (!draggedId && !draggedColumn) return;
    const edge = 64;
    if (event.clientY < edge) window.scrollBy(0, -16);
    else if (event.clientY > window.innerHeight - edge) window.scrollBy(0, 16);
    const scroller = document.querySelector(view === 'board' ? '.board' : '.gantt-scroll');
    if (!scroller) return;
    const rect = scroller.getBoundingClientRect();
    if (event.clientX < Math.max(rect.left, edge)) scroller.scrollLeft -= 16;
    else if (event.clientX > Math.min(rect.right, window.innerWidth - edge)) scroller.scrollLeft += 16;
  }
  function dragOverTask(event, task) {
    if (draggedId === task.id) return;
    dropTargetId = task.id;
    dropPlacement = event.clientY < event.currentTarget.getBoundingClientRect().top + event.currentTarget.offsetHeight / 2 ? 'before' : 'after';
  }
  function dragOverColumn(statusKey) { if (draggedId) dropStatus = statusKey; }
  function dropOnTask(event, target, status = '') {
    event.stopPropagation();
    const placement = event.clientY < event.currentTarget.getBoundingClientRect().top + event.currentTarget.offsetHeight / 2 ? 'before' : 'after';
    reorderTask(target.id, placement, status);
  }
  function moveRelative(task, direction, mode = view) {
    const group = mode === 'board' ? tasks.filter((item) => item.status === task.status) : tasks;
    const index = group.findIndex((item) => item.id === task.id);
    const target = group[index + direction];
    if (!target) return;
    draggedId = task.id;
    reorderTask(target.id, direction < 0 ? 'before' : 'after', task.status);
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
    if (draggedId) return reorderTask('', 'end', statusKey);
    if (!draggedColumn || draggedColumn === statusKey) return;
    const next = [...statuses];
    const source = next.splice(next.findIndex(([key]) => key === draggedColumn), 1)[0];
    const target = next.findIndex(([key]) => key === statusKey);
    const placement = event.clientX < event.currentTarget.getBoundingClientRect().left + event.currentTarget.offsetWidth / 2 ? 0 : 1;
    next.splice(target + placement, 0, source);
    draggedColumn = '';
    saveColumnOrder(next);
  }
  onMount(() => load());
  $: if (view !== loadedView) { loadedView = view; load(); }
</script>

<svelte:window on:dragover={autoScrollDuringDrag} on:pointermove={updateGanttGesture} on:pointerup={finishGanttGesture} on:pointercancel={cancelGanttGesture} />

<section class="workspace" aria-label={$t('项目工作区')}>
  <header><div><p class="eyebrow">{$t('项目工作区')}</p><h2>{$t('任务与进度')}</h2></div><div class="actions">{#if canManage}<button type="button" on:click={() => showDeleted = !showDeleted}>{$t('已删除任务')}</button>{/if}{#if canWrite}<button class="primary" type="button" on:click={() => edit()}>{$t('新建任务')}</button>{/if}</div></header>
  {#if showDeleted && canManage}<DeletedTasks {projectId} {token} on:restored={() => load()} />{/if}
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{#if !tasks.length && !editing}<button type="button" class="secondary" on:click={() => load()}>{$t('重试')}</button>{/if}{/if}
  {#if editing}
    <form class="task-form" on:submit|preventDefault={save}>
      {#if canWrite}
        <label>{$t('任务名称')}<input bind:value={title} maxlength="160" required /></label>
        <label>{$t('任务说明')}<textarea bind:value={description} maxlength="20000" rows="3"></textarea></label>
        <div class="fields"><div><span>{$t('状态')}</span><Select bind:value={status} ariaLabel={$t('状态')} options={statuses.map(([value, label]) => ({ value, label: $t(label) }))} /></div><div><span>{$t('任务边框色')}</span><Select bind:value={borderColor} ariaLabel={$t('任务边框色')} options={borderColors.map(([value, label]) => ({ value, label: $t(label) }))} /></div><label>{$t('开始日期')}<input type="date" bind:value={start} disabled={hasPredecessors} /></label><label>{$t('结束日期')}<input type="date" bind:value={end} min={start || undefined} /></label><label>{$t('工期（天）')}<input type="number" min="1" max="365000" step="1" bind:value={duration} /></label></div>
        <TaskAssignees {projectId} {token} bind:value={assignees} />
        {#if previewStart}<p>{$t('预计开始日期')}：{previewStart}</p>{/if}
        {#if previewEnd}<p>{$t('预计结束日期')}：{previewEnd}</p>{/if}
        {#if previewDuration && (duration === '' || duration == null)}<p>{$t('工期（天）')}：{previewDuration}</p>{/if}
      {:else}
        <h3>{title}</h3><p>{description}</p><p>{$t(statuses.find(([key]) => key === status)?.[1])} · {start || '—'} → {end || '—'}</p>
      {/if}
      {#if editing.id}{#key editing.id}<TaskPredecessors {projectId} taskId={editing.id} {token} {canWrite} on:change={(event) => hasPredecessors = event.detail.hasPredecessors} on:updated={refreshSchedule} />{/key}{/if}
      {#if editing.id}{#key editing.id}<TaskChecklist {projectId} taskId={editing.id} {token} {canWrite} on:updated={() => load()} />{/key}{/if}
      {#if editing.id}{#key editing.id}<TaskComments {projectId} taskId={editing.id} {token} {canWrite} on:updated={() => load()} />{/key}{/if}
      <div class="actions">{#if canWrite}<button class="primary" type="submit" disabled={saving}>{$t('保存')}</button>{#if editing.id}<button type="button" disabled={saving} on:click={deleteTask}>{$t('删除任务')}</button>{/if}{/if}<button type="button" on:click={() => editing = null}>{$t('关闭')}</button></div>
    </form>
  {/if}
  {#if !tasks.length && !loading && !error}<p class="empty">{$t('暂无任务。')}</p>{/if}
  {#if view === 'board'}
    <div class="board">{#each statuses as [key, label], index (key)}<section class="column" class:drop-column={draggedColumn && draggedColumn !== key} class:drop-task-column={dropStatus === key && !!draggedId} role="region" aria-label={$t(label)} on:dragover|preventDefault={() => dragOverColumn(key)} on:drop|preventDefault={(event) => dropOnColumn(event, key)}><h3 draggable={canWrite} tabindex={canWrite ? 0 : undefined} on:dragstart={() => draggedColumn = key} on:dragend={clearDrag} on:keydown={(event) => { if (event.key === 'ArrowLeft') { event.preventDefault(); moveColumn(key, -1); } if (event.key === 'ArrowRight') { event.preventDefault(); moveColumn(key, 1); } }}><span>{$t(label)}</span><span class="column-actions">{tasks.filter((task) => task.status === key).length}{#if canWrite}<button type="button" aria-label={`${$t('向上移动')} · ${$t(label)}`} title={$t('向上移动')} disabled={saving || index === 0} on:click={() => moveColumn(key, -1)}>↑</button><button type="button" aria-label={`${$t('向下移动')} · ${$t(label)}`} title={$t('向下移动')} disabled={saving || index === statuses.length - 1} on:click={() => moveColumn(key, 1)}>↓</button>{/if}</span></h3>{#each tasks.filter((task) => task.status === key) as task (task.id)}<article class="task" class:overdue={task.overdue} class:status-progress={task.status === 'in_progress'} class:status-submitted={task.status === 'submitted'} class:status-done={task.status === 'completed'} class:status-cancelled={task.status === 'cancelled'} class:edge-red={task.borderColor === 'red'} class:edge-orange={task.borderColor === 'orange'} class:edge-yellow={task.borderColor === 'yellow'} class:edge-green={task.borderColor === 'green'} class:edge-blue={task.borderColor === 'blue'} class:edge-purple={task.borderColor === 'purple'} class:drop-before={dropTargetId === task.id && dropPlacement === 'before'} class:drop-after={dropTargetId === task.id && dropPlacement === 'after'} draggable={canWrite} on:dragstart={() => draggedId = task.id} on:dragend={clearDrag} on:dragover|preventDefault={(event) => dragOverTask(event, task)} on:drop|preventDefault={(event) => dropOnTask(event, task, key)}><strong>{task.title}</strong>{#if task.description}<p>{task.description}</p>{/if}{#if task.overdue}<small class="late">{$t('超期未完成')}</small>{/if}{#if task.start || task.end}<small>{task.start || '—'} → {task.end || '—'}</small>{/if}{#if task.checklistTotal}<small>{$t('任务清单')} {task.checklistDone}/{task.checklistTotal}</small>{/if}{#if task.commentCount}<small>{$t('评论')} {task.commentCount}</small>{/if}<footer>{#if canWrite}<span class="move-buttons"><button type="button" aria-label={$t('向上移动')} title={$t('向上移动')} disabled={tasks.filter((item) => item.status === key)[0]?.id === task.id} on:click={() => moveRelative(task, -1, 'board')}><svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 13V3M4.5 6.5 8 3l3.5 3.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg></button><button type="button" aria-label={$t('向下移动')} title={$t('向下移动')} disabled={tasks.filter((item) => item.status === key).at(-1)?.id === task.id} on:click={() => moveRelative(task, 1, 'board')}><svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10m-3.5-3.5L8 13l3.5-3.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg></button></span>{/if}{#if canViewDetail}<button type="button" on:click={() => edit(task)}>{$t(canWrite ? '编辑' : '查看')}</button>{/if}<span class="assignee-avatars">{#each task.assignees || [] as person (person.id)}{#if person.avatarUrl}<img src={person.avatarUrl} alt={person.name} title={person.name} loading="lazy" />{:else}<span class="avatar" title={person.name} aria-label={person.name}></span>{/if}{/each}</span></footer></article>{/each}</section>{/each}</div>
  {:else if view === 'gantt' && tasks.length}
    <div class="gantt-scroll"><div class="gantt"><div class="gantt-head"><span>{$t('任务名称')}</span><div>{#each ticks as tick}<time>{tick}</time>{/each}</div></div>{#each tasks as task (task.id)}<div class="gantt-row" class:drop-before={dropTargetId === task.id && dropPlacement === 'before'} class:drop-after={dropTargetId === task.id && dropPlacement === 'after'} draggable={canWrite} on:dragstart={() => draggedId = task.id} on:dragend={clearDrag} on:dragover|preventDefault={(event) => dragOverTask(event, task)} on:drop|preventDefault={(event) => dropOnTask(event, task)}><span class="gantt-name"><button type="button" disabled={!canViewDetail} on:click={() => edit(task)}>{task.title}</button>{#if canWrite}<span class="move-buttons"><button type="button" aria-label={$t('向上移动')} title={$t('向上移动')} disabled={tasks[0]?.id === task.id} on:click={() => moveRelative(task, -1, 'gantt')}><svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 13V3M4.5 6.5 8 3l3.5 3.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg></button><button type="button" aria-label={$t('向下移动')} title={$t('向下移动')} disabled={tasks.at(-1)?.id === task.id} on:click={() => moveRelative(task, 1, 'gantt')}><svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10m-3.5-3.5L8 13l3.5-3.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg></button></span>{/if}</span><div class="track" role="group" aria-label={`${task.title} · ${task.start || $t('未排期')} — ${task.end || $t('未排期')} · ${$t(statuses.find(([key]) => key === task.status)?.[1])}`}>{#if task.start && task.end}<span class="bar" class:done={task.status === 'completed'} class:status-open={task.status === 'open'} class:status-progress={task.status === 'in_progress'} class:status-submitted={task.status === 'submitted'} class:overdue={task.overdue} class:cancelled={task.status === 'cancelled'} style={barStyle(task)}>{#if canWrite && !task.hasPredecessors}<button class="bar-control bar-start" type="button" aria-label={$t('调整开始日期')} on:pointerdown|preventDefault|stopPropagation={(event) => beginGanttGesture(event, task, 'start')} on:keydown={(event) => nudgeGanttDate(event, task, 'start')}></button><button class="bar-control bar-move" type="button" aria-label={$t('平移任务日期')} on:pointerdown|preventDefault|stopPropagation={(event) => beginGanttGesture(event, task, 'move')} on:keydown={(event) => nudgeGanttDate(event, task, 'move')} on:click={() => canViewDetail && edit(task)}></button>{:else if !canWrite && canViewDetail}<button class="bar-control bar-open" type="button" aria-label={$t('查看任务')} on:click={() => edit(task)}></button>{/if}{#if canWrite}<button class="bar-control bar-end" type="button" aria-label={$t('调整结束日期')} on:pointerdown|preventDefault|stopPropagation={(event) => beginGanttGesture(event, task, 'end')} on:keydown={(event) => nudgeGanttDate(event, task, 'end')}></button>{/if}</span>{:else if canWrite}<button type="button" class="unscheduled" on:click={() => edit(task)}>{$t('设置日期')}</button>{:else}<span class="unscheduled-label">{$t('未排期')}</span>{/if}</div></div>{/each}</div></div>
  {/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}
</section>

<style>
  .workspace { margin: 28px 0; padding: 24px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); }
  header, .actions { display:flex; justify-content:space-between; align-items:center; gap:16px; flex-wrap:wrap; } h2,h3,p { margin:0; } .eyebrow { color:var(--ink-muted); font-size:12px; margin-bottom:5px; } h2 { font-size:24px; }
  .tabs { display:flex; gap:8px; margin:20px 0; border-bottom:1px solid var(--border-subtle); } .tabs button { border:0; border-bottom:2px solid transparent; padding:10px 14px; background:transparent; color:var(--ink-muted); cursor:pointer; } .tabs button.active { color:var(--accent-deep); border-color:var(--accent); }
  .board { display:grid; grid-auto-columns:minmax(210px, 1fr); grid-auto-flow:column; gap:12px; overflow-x:auto; align-items:start; } .column { min-height:130px; padding:12px; border-radius:var(--radius-sm); background:var(--surface-soft); } .column.drop-column, .column.drop-task-column { outline:1px dashed var(--accent); outline-offset:2px; } .column h3 { display:flex; justify-content:space-between; margin:0 0 12px; font-size:14px; cursor:grab; touch-action:pan-y; } .column h3:active { cursor:grabbing; } .column h3:focus-visible { outline:2px solid var(--accent); outline-offset:3px; } .column h3 span { color:var(--ink-muted); } .column-actions { display:flex; align-items:center; gap:4px; } .column-actions button { min-width:28px; min-height:28px; padding:2px 5px; border:1px solid var(--border-subtle); border-radius:4px; background:var(--surface); color:var(--ink-secondary); cursor:pointer; } .column-actions button:disabled { opacity:.45; cursor:default; }
  .task { position:relative; display:grid; gap:10px; margin-top:8px; padding:14px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); background:var(--surface-elevated); } .task.drop-before::before, .task.drop-after::after { position:absolute; z-index:2; left:2px; right:2px; height:3px; border-radius:2px; background:var(--accent-bright); content:''; pointer-events:none; } .task.drop-before::before { top:-5px; } .task.drop-after::after { bottom:-5px; } .task.status-progress { background:#112c38; } .task.status-submitted { background:#291e36; } .task.status-done { background:#102a1b; } .task.status-cancelled { background:#1a211d; } .task.overdue { background:var(--warn-bg); } .task.edge-red { border-color:#c43b3b; } .task.edge-orange { border-color:#d26a28; } .task.edge-yellow { border-color:#a78300; } .task.edge-green { border-color:#168553; } .task.edge-blue { border-color:#2476ad; } .task.edge-purple { border-color:#8057aa; } .task p, .task small { color:var(--ink-muted); font-size:12px; overflow-wrap:anywhere; } .task button { justify-self:start; } .task .late { color:var(--warn-ink); font-weight:700; } .task footer { display:flex; flex-wrap:wrap; justify-content:space-between; align-items:center; gap:8px; } .move-buttons { display:inline-flex; flex-wrap:nowrap; gap:4px; flex:none; } .move-buttons button { display:inline-grid; flex:0 0 28px; place-items:center; width:28px; min-width:28px; min-height:28px; padding:5px; } .move-buttons svg { width:14px; height:14px; } .task footer > button { flex:none; min-height:28px; padding:4px 7px; white-space:nowrap; } .assignee-avatars { display:flex; justify-content:flex-end; } .assignee-avatars img,.assignee-avatars .avatar { width:26px; height:26px; margin-left:-6px; border:2px solid var(--surface); border-radius:50%; object-fit:cover; background:var(--surface-tint); }
  .task-form { display:grid; gap:14px; padding:18px; margin-bottom:20px; border:1px solid var(--border-default); border-radius:var(--radius-sm); } label, .fields > div { display:grid; gap:6px; font-size:13px; } input, textarea { width:100%; padding:10px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-primary); font:inherit; } .fields { display:grid; grid-template-columns:repeat(auto-fit,minmax(160px,1fr)); gap:12px; } .actions { justify-content:flex-start; }
  .gantt-scroll { overflow-x:auto; } .gantt { min-width:700px; } .gantt-head,.gantt-row { display:grid; grid-template-columns:280px 1fr; gap:16px; align-items:center; min-height:48px; border-bottom:1px solid var(--border-subtle); } .gantt-row.drop-before { box-shadow:inset 0 2px var(--accent-bright); } .gantt-row.drop-after { box-shadow:inset 0 -2px var(--accent-bright); } .gantt-head { color:var(--ink-muted); font-size:12px; } .gantt-head div { display:flex; justify-content:space-between; gap:8px; } .gantt-head time { white-space:nowrap; } .gantt-row button { overflow:hidden; text-align:left; text-overflow:ellipsis; white-space:nowrap; border:0; background:none; color:var(--ink-primary); } .gantt-name { display:flex; min-width:0; align-items:center; gap:6px; } .gantt-name > button { flex:1; min-width:0; } .track { position:relative; height:24px; background:repeating-linear-gradient(to right, var(--surface-soft) 0, var(--surface-soft) calc(20% - 1px), var(--border-subtle) 20%); border-radius:4px; } .bar { position:absolute; top:5px; height:14px; min-width:4px; border-radius:4px; background:var(--accent); } .bar.status-progress { background:#2582bd; } .bar.status-submitted { background:#7654a4; } .bar.done { background:#47845d; } .bar.overdue { background:#b98218; } .bar.cancelled { background:var(--ink-muted); } .bar-control { position:absolute; top:0; z-index:1; height:14px; padding:0; border:0; border-radius:0; background:transparent; touch-action:none; } .bar-start,.bar-end { width:9px; cursor:ew-resize; } .bar-start { left:0; } .bar-end { right:0; } .bar-move,.bar-open { left:9px; right:9px; cursor:ew-resize; } .bar-control:focus-visible { outline:2px solid var(--ink-primary); outline-offset:1px; } .unscheduled,.unscheduled-label { position:absolute; top:2px; padding:3px 8px; border:1px dashed var(--border-default) !important; border-radius:4px; color:var(--ink-muted) !important; background:var(--surface-elevated) !important; font-size:11px; } .unscheduled { cursor:pointer; } .empty { padding:16px 0; color:var(--ink-muted); }
  @media (max-width:600px) { .workspace { padding:16px; } .board { grid-auto-columns:230px; } }
</style>
