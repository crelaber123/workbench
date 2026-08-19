import { useCallback, useEffect, useMemo, useRef, useState, type MouseEvent } from 'react'
import { createPortal } from 'react-dom'
import { useSearchParams } from 'react-router-dom'
import {
  createMemo,
  createMemoFolder,
  deleteMemo,
  deleteMemoFolder,
  getMemo,
  listMemoFolders,
  listMemos,
  searchMemos,
  updateMemo,
  updateMemoFolder,
  type Memo,
  type MemoFolder,
} from '../api/memo'
import MemoMarkdown from '../components/MemoMarkdown'
import ThemeSelect from '../components/ThemeSelect'

type FolderFilter = 'all' | 'none' | number

type FolderNode = MemoFolder & { children: FolderNode[] }

function buildTree(flat: MemoFolder[]): FolderNode[] {
  const map = new Map<number, FolderNode>()
  for (const f of flat) {
    map.set(f.id, { ...f, children: [] })
  }
  const roots: FolderNode[] = []
  for (const f of flat) {
    const node = map.get(f.id)!
    if (f.parentId > 0 && map.has(f.parentId)) {
      map.get(f.parentId)!.children.push(node)
    } else {
      roots.push(node)
    }
  }
  return roots
}

function folderOpts(filter: FolderFilter): { cursor?: number; folderId?: number } | undefined {
  if (filter === 'all') return undefined
  if (filter === 'none') return { folderId: 0 }
  return { folderId: filter }
}

/** Root children = depth 1; max nesting is 3. */
const MAX_FOLDER_DEPTH = 3

function folderDepth(flat: MemoFolder[], id: number): number {
  if (id <= 0) return 0
  const parent = new Map<number, number>()
  for (const f of flat) parent.set(f.id, f.parentId)
  if (!parent.has(id)) return 0
  let depth = 0
  let cur = id
  for (let i = 0; i < 64 && cur > 0; i++) {
    depth++
    cur = parent.get(cur) ?? 0
  }
  return depth
}

function folderSubtreeHeight(flat: MemoFolder[], rootId: number): number {
  const children = new Map<number, number[]>()
  for (const f of flat) {
    const list = children.get(f.parentId) || []
    list.push(f.id)
    children.set(f.parentId, list)
  }
  const height = (id: number): number => {
    const kids = children.get(id) || []
    let maxChild = 0
    for (const c of kids) maxChild = Math.max(maxChild, height(c))
    return maxChild + 1
  }
  return height(rootId)
}

function folderMoveExceedsMax(flat: MemoFolder[], id: number, newParentId: number): boolean {
  const newDepth = newParentId <= 0 ? 1 : folderDepth(flat, newParentId) + 1
  return newDepth + folderSubtreeHeight(flat, id) - 1 > MAX_FOLDER_DEPTH
}

/** true if maybeChildId is id or under id */
function isFolderDescendant(flat: MemoFolder[], id: number, maybeChildId: number): boolean {
  if (maybeChildId === 0) return false
  if (maybeChildId === id) return true
  const parent = new Map<number, number>()
  for (const f of flat) parent.set(f.id, f.parentId)
  let cur = maybeChildId
  for (let i = 0; i < 64 && cur > 0; i++) {
    if (cur === id) return true
    cur = parent.get(cur) ?? 0
  }
  return false
}

export default function MemosPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [list, setList] = useState<Memo[]>([])
  const [folders, setFolders] = useState<MemoFolder[]>([])
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState('')
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [editing, setEditing] = useState(false)
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [isTodo, setIsTodo] = useState(false)
  const [isDone, setIsDone] = useState(false)
  const [tagText, setTagText] = useState('')
  const [folderId, setFolderId] = useState(0)
  const [saving, setSaving] = useState(false)
  const [creating, setCreating] = useState(false)
  const [searchOpen, setSearchOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [activeQuery, setActiveQuery] = useState('')
  const [folderFilter, setFolderFilter] = useState<FolderFilter>('all')
  const [renamingId, setRenamingId] = useState<number | null>(null)
  const [renameText, setRenameText] = useState('')
  const searchInputRef = useRef<HTMLInputElement>(null)
  const deepLinkHandled = useRef<string | null>(null)

  const selected = list.find((m) => m.id === selectedId) || null
  const folderTree = useMemo(() => buildTree(folders), [folders])

  const refreshFolders = useCallback(async () => {
    const data = await listMemoFolders()
    setFolders(data.list || [])
  }, [])

  const refresh = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const q = activeQuery.trim()
      const data = q
        ? await searchMemos(q)
        : await listMemos(folderOpts(folderFilter))
      setList(data.list)
      setHasMore(data.hasMore)
      if (q || folderFilter !== 'all') {
        setSelectedId((prev) =>
          prev != null && data.list.some((m) => m.id === prev) ? prev : null,
        )
      }
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [activeQuery, folderFilter])

  useEffect(() => {
    void refreshFolders().catch((e: Error) => setError(e.message || '加载文件夹失败'))
  }, [refreshFolders])

  useEffect(() => {
    void refresh()
  }, [refresh])

  useEffect(() => {
    const raw = searchParams.get('id')
    if (!raw) {
      deepLinkHandled.current = null
      return
    }
    if (deepLinkHandled.current === raw) return
    const id = Number(raw)
    if (!Number.isFinite(id) || id <= 0) {
      deepLinkHandled.current = raw
      setSearchParams({}, { replace: true })
      return
    }

    if (folderFilter !== 'all' || activeQuery || searchOpen) {
      setFolderFilter('all')
      setSearchOpen(false)
      setQuery('')
      setActiveQuery('')
      setCreating(false)
      setEditing(false)
      return
    }

    if (loading) return

    deepLinkHandled.current = raw
    setCreating(false)
    setEditing(false)

    void (async () => {
      try {
        if (list.some((m) => m.id === id)) {
          setSelectedId(id)
        } else {
          const m = await getMemo(id)
          setList((prev) => (prev.some((x) => x.id === m.id) ? prev : [m, ...prev]))
          setSelectedId(m.id)
        }
      } catch (e) {
        setError((e as Error).message || '备忘不存在')
      } finally {
        setSearchParams({}, { replace: true })
      }
    })()
  }, [searchParams, setSearchParams, loading, list, folderFilter, activeQuery, searchOpen])

  useEffect(() => {
    if (!searchOpen) return
    const t = window.setTimeout(() => setActiveQuery(query.trim()), 300)
    return () => window.clearTimeout(t)
  }, [query, searchOpen])

  useEffect(() => {
    if (searchOpen) searchInputRef.current?.focus()
  }, [searchOpen])

  useEffect(() => {
    if (creating) return
    setEditing(false)
  }, [selectedId, creating])

  useEffect(() => {
    if (creating) return
    if (!selected) {
      setTitle('')
      setBody('')
      setIsTodo(false)
      setIsDone(false)
      setTagText('')
      setFolderId(0)
      return
    }
    setTitle(selected.title)
    setBody(selected.body)
    setIsTodo(selected.isTodo === 1)
    setIsDone(selected.isDone === 1)
    setTagText((selected.tags || []).map((t) => t.name).join(', '))
    setFolderId(selected.folderId || 0)
  }, [selected, creating])

  function closeSearch() {
    setSearchOpen(false)
    setQuery('')
    setActiveQuery('')
  }

  async function loadMore() {
    if (!hasMore || loadingMore || list.length === 0) return
    setLoadingMore(true)
    try {
      const last = list[list.length - 1]
      const q = activeQuery.trim()
      const base = folderOpts(folderFilter) || {}
      const data = q
        ? await searchMemos(q, last.id)
        : await listMemos({ ...base, cursor: last.id })
      setList((prev) => prev.concat(data.list))
      setHasMore(data.hasMore)
    } catch (e) {
      setError((e as Error).message || '加载更多失败')
    } finally {
      setLoadingMore(false)
    }
  }

  function onNew() {
    if (searchOpen || query || activeQuery) {
      setSearchOpen(false)
      setQuery('')
      setActiveQuery('')
    }
    const createFolderId = typeof folderFilter === 'number' ? folderFilter : 0
    setCreating(true)
    setSelectedId(null)
    setEditing(true)
    setTitle('')
    setBody('')
    setIsTodo(false)
    setIsDone(false)
    setTagText('')
    setFolderId(createFolderId)
    setError('')
  }

  function onCancelEdit() {
    if (creating) {
      setCreating(false)
      setEditing(false)
      setTitle('')
      setBody('')
      setIsTodo(false)
      setIsDone(false)
      setTagText('')
      setFolderId(0)
      return
    }
    if (!selected) {
      setEditing(false)
      return
    }
    setTitle(selected.title)
    setBody(selected.body)
    setIsTodo(selected.isTodo === 1)
    setIsDone(selected.isDone === 1)
    setTagText((selected.tags || []).map((t) => t.name).join(', '))
    setFolderId(selected.folderId || 0)
    setEditing(false)
  }

  async function onSave() {
    setSaving(true)
    setError('')
    try {
      const tagNames = tagText
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
      if (creating) {
        const m = await createMemo({
          title: title.trim(),
          body,
          isTodo: isTodo ? 1 : 0,
          isDone: isDone ? 1 : 0,
          folderId,
          tagNames,
        })
        setCreating(false)
        await refresh()
        setSelectedId(m.id)
        setEditing(false)
      } else {
        if (!selectedId) return
        await updateMemo(selectedId, {
          title,
          body,
          isTodo: isTodo ? 1 : 0,
          isDone: isDone ? 1 : 0,
          folderId,
          tagNames,
        })
        await refresh()
        setEditing(false)
      }
    } catch (e) {
      setError((e as Error).message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  async function onDelete() {
    if (creating || !selectedId) return
    setSaving(true)
    try {
      await deleteMemo(selectedId)
      setSelectedId(null)
      setEditing(false)
      await refresh()
    } catch (e) {
      setError((e as Error).message || '删除失败')
    } finally {
      setSaving(false)
    }
  }

  function selectMemo(id: number) {
    setCreating(false)
    setSelectedId(id)
  }

  async function onCreateFolder(parentId = 0) {
    if (parentId > 0 && folderDepth(folders, parentId) >= MAX_FOLDER_DEPTH) {
      setError('文件夹最多支持三级')
      return
    }
    setSaving(true)
    setError('')
    try {
      const f = await createMemoFolder({ name: '新文件夹', parentId })
      await refreshFolders()
      setFolderFilter(f.id)
      setRenamingId(f.id)
      setRenameText(f.name)
    } catch (e) {
      setError((e as Error).message || '创建文件夹失败')
    } finally {
      setSaving(false)
    }
  }

  async function onRenameFolder(id: number) {
    const name = renameText.trim()
    if (!name) return
    setSaving(true)
    setError('')
    try {
      await updateMemoFolder(id, { name })
      setRenamingId(null)
      setRenameText('')
      await refreshFolders()
    } catch (e) {
      setError((e as Error).message || '重命名失败')
    } finally {
      setSaving(false)
    }
  }

  async function doDeleteFolder(id: number) {
    setSaving(true)
    setError('')
    try {
      await deleteMemoFolder(id)
      if (folderFilter === id) setFolderFilter('all')
      setSelectedId(null)
      setDeleteConfirm(null)
      setFolderMenu(null)
      await refreshFolders()
      await refresh()
    } catch (e) {
      const msg = (e as Error).message || '删除文件夹失败'
      setDeleteConfirm(null)
      setError(msg)
    } finally {
      setSaving(false)
    }
  }

  async function moveFolder(id: number, parentId: number) {
    if (id === parentId) return
    if (isFolderDescendant(folders, id, parentId)) {
      setError('不能把文件夹移到自己的子文件夹下')
      return
    }
    if (folderMoveExceedsMax(folders, id, parentId)) {
      setError('文件夹最多支持三级')
      return
    }
    setSaving(true)
    setError('')
    try {
      await updateMemoFolder(id, { parentId })
      await refreshFolders()
    } catch (e) {
      setError((e as Error).message || '移动文件夹失败')
    } finally {
      setSaving(false)
      setDragFolderId(null)
      setDropTargetId(null)
    }
  }

  const [folderMenu, setFolderMenu] = useState<{
    id: number
    name: string
    depth: number
    x: number
    y: number
  } | null>(null)
  const [deleteConfirm, setDeleteConfirm] = useState<{ id: number; name: string } | null>(null)
  const [dragFolderId, setDragFolderId] = useState<number | null>(null)
  const [dropTargetId, setDropTargetId] = useState<number | 'root' | null>(null)

  useEffect(() => {
    if (!folderMenu) return
    const close = (e: Event) => {
      const el = e.target as Element | null
      if (el?.closest?.('.folder-ctx-menu')) return
      setFolderMenu(null)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setFolderMenu(null)
    }
    const t = window.setTimeout(() => {
      window.addEventListener('pointerdown', close, true)
      window.addEventListener('scroll', close, true)
      window.addEventListener('keydown', onKey)
    }, 0)
    return () => {
      window.clearTimeout(t)
      window.removeEventListener('pointerdown', close, true)
      window.removeEventListener('scroll', close, true)
      window.removeEventListener('keydown', onKey)
    }
  }, [folderMenu])

  function showFolderMenu(node: FolderNode, clientX: number, clientY: number, depth: number) {
    setFolderFilter(node.id)
    const pad = 8
    const menuW = 148
    const canNest = depth < MAX_FOLDER_DEPTH - 1
    const menuH = canNest ? 132 : 96
    const x = Math.min(Math.max(pad, clientX), window.innerWidth - menuW - pad)
    const y = Math.min(Math.max(pad, clientY), window.innerHeight - menuH - pad)
    setFolderMenu({ id: node.id, name: node.name, depth, x, y })
  }

  function openFolderMenu(e: MouseEvent, node: FolderNode, depth: number) {
    e.preventDefault()
    e.stopPropagation()
    showFolderMenu(node, e.clientX, e.clientY, depth)
  }

  function FolderIcon() {
    return (
      <svg className="folder-icon" viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
        <path
          fill="currentColor"
          d="M10 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z"
        />
      </svg>
    )
  }

  function renderFolderNodes(nodes: FolderNode[], depth: number) {
    return nodes.map((node) => (
      <div key={node.id} className="folder-node" style={{ paddingLeft: depth * 12 }}>
        {renamingId === node.id ? (
          <div className="folder-rename-row">
            <input
              value={renameText}
              onChange={(e) => setRenameText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') void onRenameFolder(node.id)
                if (e.key === 'Escape') setRenamingId(null)
              }}
              autoFocus
            />
            <button type="button" className="ghost" onClick={() => void onRenameFolder(node.id)}>
              保存
            </button>
          </div>
        ) : (
          <div
            className={[
              'folder-row',
              dragFolderId === node.id ? 'is-dragging' : '',
              dropTargetId === node.id ? 'is-drop-target' : '',
            ]
              .filter(Boolean)
              .join(' ')}
            onDragOver={(e) => {
              if (dragFolderId == null || dragFolderId === node.id) return
              if (folderMoveExceedsMax(folders, dragFolderId, node.id)) return
              e.preventDefault()
              e.dataTransfer.dropEffect = 'move'
              setDropTargetId(node.id)
            }}
            onDragLeave={() => {
              setDropTargetId((cur) => (cur === node.id ? null : cur))
            }}
            onDrop={(e) => {
              e.preventDefault()
              const raw = e.dataTransfer.getData('text/plain')
              const id = Number(raw || dragFolderId)
              if (!id || id === node.id) return
              void moveFolder(id, node.id)
            }}
          >
            <span
              className="folder-drag"
              title="拖拽调整归属"
              draggable
              onDragStart={(e) => {
                e.stopPropagation()
                setDragFolderId(node.id)
                e.dataTransfer.setData('text/plain', String(node.id))
                e.dataTransfer.effectAllowed = 'move'
              }}
              onDragEnd={() => {
                setDragFolderId(null)
                setDropTargetId(null)
              }}
            >
              ⋮⋮
            </span>
            <button
              type="button"
              className={folderFilter === node.id ? 'folder-item active' : 'folder-item'}
              title="拖拽手柄可调整归属；··· 或右键打开菜单"
              onClick={() => setFolderFilter(node.id)}
              onContextMenu={(e) => openFolderMenu(e, node, depth)}
            >
              <FolderIcon />
              <span className="folder-name">{node.name}</span>
            </button>
            <button
              type="button"
              className="folder-more"
              title="更多"
              aria-label="文件夹菜单"
              onClick={(e) => {
                e.stopPropagation()
                const rect = e.currentTarget.getBoundingClientRect()
                showFolderMenu(node, rect.right, rect.bottom + 4, depth)
              }}
              onContextMenu={(e) => openFolderMenu(e, node, depth)}
            >
              ···
            </button>
          </div>
        )}
        {node.children.length ? renderFolderNodes(node.children, depth + 1) : null}
      </div>
    ))
  }

  const viewTags = selected?.tags || []
  const folderLabel =
    selected?.folderId && folders.find((f) => f.id === selected.folderId)?.name

  return (
    <div className="memos-layout">
      <aside className="memo-folders">
        <div className="section-head">
          <h2>文件夹</h2>
          <button
            type="button"
            className="icon-btn folder-add-btn"
            title="新建文件夹"
            aria-label="新建文件夹"
            disabled={saving}
            onClick={() => void onCreateFolder(0)}
          >
            <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
              <path
                fill="currentColor"
                d="M20 6h-8l-2-2H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2zm-1 8h-3v3h-2v-3h-3v-2h3V9h2v3h3v2z"
              />
            </svg>
          </button>
        </div>
        <button
          type="button"
          className={[
            'folder-item',
            folderFilter === 'all' ? 'active' : '',
            dropTargetId === 'root' ? 'is-drop-target' : '',
          ]
            .filter(Boolean)
            .join(' ')}
          title="拖到此处移到根级"
          onClick={() => setFolderFilter('all')}
          onDragOver={(e) => {
            if (dragFolderId == null) return
            e.preventDefault()
            e.dataTransfer.dropEffect = 'move'
            setDropTargetId('root')
          }}
          onDragLeave={() => setDropTargetId((cur) => (cur === 'root' ? null : cur))}
          onDrop={(e) => {
            e.preventDefault()
            const raw = e.dataTransfer.getData('text/plain')
            const id = Number(raw || dragFolderId)
            if (!id) return
            void moveFolder(id, 0)
          }}
        >
          <FolderIcon />
          <span className="folder-name">全部</span>
        </button>
        <button
          type="button"
          className={folderFilter === 'none' ? 'folder-item active' : 'folder-item'}
          onClick={() => setFolderFilter('none')}
        >
          <FolderIcon />
          <span className="folder-name">未分类</span>
        </button>
        <div className="folder-tree">{renderFolderNodes(folderTree, 0)}</div>
      </aside>

      {folderMenu
        ? createPortal(
            <div
              className="folder-ctx-menu"
              style={{ left: folderMenu.x, top: folderMenu.y }}
              role="menu"
              onPointerDown={(e) => e.stopPropagation()}
              onContextMenu={(e) => e.preventDefault()}
            >
              {folderMenu.depth < MAX_FOLDER_DEPTH - 1 ? (
                <button
                  type="button"
                  role="menuitem"
                  onClick={() => {
                    const id = folderMenu.id
                    setFolderMenu(null)
                    void onCreateFolder(id)
                  }}
                >
                  新建子文件夹
                </button>
              ) : null}
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  setRenamingId(folderMenu.id)
                  setRenameText(folderMenu.name)
                  setFolderMenu(null)
                }}
              >
                重命名
              </button>
              <button
                type="button"
                role="menuitem"
                className="danger-text"
                onClick={() => {
                  setDeleteConfirm({ id: folderMenu.id, name: folderMenu.name })
                  setFolderMenu(null)
                }}
              >
                删除
              </button>
            </div>,
            document.body,
          )
        : null}

      {deleteConfirm
        ? createPortal(
            <div className="folder-confirm-mask" onPointerDown={() => setDeleteConfirm(null)}>
              <div
                className="folder-confirm"
                role="dialog"
                aria-modal="true"
                onPointerDown={(e) => e.stopPropagation()}
              >
                <h3 className="folder-confirm-title">删除文件夹</h3>
                <p>
                  确认删除「{deleteConfirm.name}」及其子文件夹？若其中仍有备忘，将无法删除，请先移走或删除备忘。
                </p>
                <div className="folder-confirm-actions">
                  <button type="button" className="folder-confirm-cancel" onClick={() => setDeleteConfirm(null)}>
                    取消
                  </button>
                  <button
                    type="button"
                    className="folder-confirm-ok"
                    disabled={saving}
                    onClick={() => void doDeleteFolder(deleteConfirm.id)}
                  >
                    {saving ? '删除中…' : '确认删除'}
                  </button>
                </div>
              </div>
            </div>,
            document.body,
          )
        : null}

      <aside className="memo-list">
        <div className="section-head">
          <h2>备忘与灵感</h2>
          <div className="memo-head-actions">
            {!searchOpen ? (
              <button
                type="button"
                className="icon-btn"
                title="搜索"
                aria-label="搜索"
                onClick={() => setSearchOpen(true)}
              >
                <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                  <path
                    fill="currentColor"
                    d="M15.5 14h-.79l-.28-.27A6.47 6.47 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
                  />
                </svg>
              </button>
            ) : null}
            <button
              type="button"
              className="icon-btn"
              title="新建"
              aria-label="新建"
              onClick={onNew}
              disabled={saving}
            >
              <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                <path
                  fill="currentColor"
                  d="M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04a1 1 0 0 0 0-1.41l-2.34-2.34a1 1 0 0 0-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z"
                />
              </svg>
            </button>
          </div>
        </div>
        {searchOpen ? (
          <div className="memo-search-bar">
            <input
              ref={searchInputRef}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  e.preventDefault()
                  setActiveQuery(query.trim())
                } else if (e.key === 'Escape') {
                  e.preventDefault()
                  closeSearch()
                }
              }}
              placeholder="搜索标题或正文"
              aria-label="搜索备忘与灵感"
            />
            <button type="button" className="icon-btn" title="关闭搜索" aria-label="关闭搜索" onClick={closeSearch}>
              <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                <path
                  fill="currentColor"
                  d="M19 6.41 17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
                />
              </svg>
            </button>
          </div>
        ) : null}
        {loading ? <p className="muted">加载中…</p> : null}
        {error ? <p className="error">{error}</p> : null}
        {!loading && list.length === 0 ? (
          <p className="muted">{activeQuery ? '无匹配内容' : '暂无内容'}</p>
        ) : null}
        <ul className="plain-list">
          {creating ? (
            <li>
              <button type="button" className="list-item active">
                <span className="list-item-title muted">新建…</span>
              </button>
            </li>
          ) : null}
          {list.map((m) => (
            <li key={m.id}>
              <button
                type="button"
                className={!creating && m.id === selectedId ? 'list-item active' : 'list-item'}
                onClick={() => selectMemo(m.id)}
              >
                <span className="list-item-title">{m.title || '无标题'}</span>
                {m.isTodo === 1 ? (
                  <span className="list-item-status" aria-label={m.isDone === 1 ? '已完成' : '未完成'}>
                    {m.isDone === 1 ? '✓' : '○'}
                  </span>
                ) : null}
              </button>
            </li>
          ))}
        </ul>
        {hasMore ? (
          <button type="button" onClick={() => void loadMore()} disabled={loadingMore}>
            {loadingMore ? '加载中…' : '加载更多'}
          </button>
        ) : null}
      </aside>

      <section className={editing || creating ? 'memo-editor' : 'memo-viewer'}>
        {creating || (selectedId && selected && editing) ? (
          <>
            {creating ? <p className="memo-create-hint muted">新建备忘与灵感</p> : null}
            <input
              className="title-input"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="标题"
              autoFocus={creating}
            />
            <div className="check-row">
              <label className="check">
                <input type="checkbox" checked={isTodo} onChange={(e) => setIsTodo(e.target.checked)} />
                待办
              </label>
              <label className="check">
                <input
                  type="checkbox"
                  checked={isDone}
                  onChange={(e) => setIsDone(e.target.checked)}
                  disabled={!isTodo}
                />
                完成
              </label>
            </div>
            <ThemeSelect
              value={folderId}
              options={[
                { value: 0, label: '未分类' },
                ...folders.map((f) => ({ value: f.id, label: f.name })),
              ]}
              onChange={setFolderId}
              placeholder="选择文件夹"
            />
            <input value={tagText} onChange={(e) => setTagText(e.target.value)} placeholder="标签，逗号分隔" />
            <textarea
              value={body}
              onChange={(e) => setBody(e.target.value)}
              placeholder="正文 Markdown"
              rows={16}
            />
            <div className="actions">
              <button type="button" onClick={() => void onSave()} disabled={saving}>
                {creating ? '创建' : '保存'}
              </button>
              <button type="button" className="ghost" onClick={onCancelEdit} disabled={saving}>
                取消
              </button>
              {!creating ? (
                <button type="button" className="danger" onClick={() => void onDelete()} disabled={saving}>
                  删除
                </button>
              ) : null}
            </div>
          </>
        ) : !selectedId || !selected ? (
          <div className="memo-empty">
            <p className="muted">选择或新建一条备忘与灵感</p>
          </div>
        ) : (
          <>
            <header className="memo-view-head">
              <div className="memo-view-title-row">
                <h2 className="memo-view-title">{selected.title || '无标题'}</h2>
                <div className="actions memo-view-actions">
                  <button type="button" className="ghost" onClick={() => setEditing(true)}>
                    编辑
                  </button>
                  <button type="button" className="danger" onClick={() => void onDelete()} disabled={saving}>
                    删除
                  </button>
                </div>
              </div>
              <div className="memo-view-meta">
                {selected.isTodo === 1 ? (
                  <span className={selected.isDone === 1 ? 'memo-badge done' : 'memo-badge todo'}>
                    {selected.isDone === 1 ? '已完成' : '待办'}
                  </span>
                ) : null}
                <span className="memo-badge tag">{folderLabel || '未分类'}</span>
                {viewTags.map((t) => (
                  <span key={t.id} className="memo-badge tag">
                    {t.name}
                  </span>
                ))}
              </div>
            </header>
            <article className="md-prose">
              {selected.body?.trim() ? (
                <MemoMarkdown>{selected.body}</MemoMarkdown>
              ) : (
                <p className="muted">暂无正文</p>
              )}
            </article>
          </>
        )}
      </section>
    </div>
  )
}
