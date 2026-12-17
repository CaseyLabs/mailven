<script lang="ts">
  // ChatLowActions — the bar atop the Low priority filter: its chat count,
  // with "Archive all" (undoable) and "Mark all read" for every unpinned low
  // chat in scope, loaded or not.
  import Icon from '@iconify/svelte'
  import { _ } from '$lib/i18n'
  import { chatList, type ChatItem } from '$lib/stores/chat.svelte'
  import { toasts } from '$lib/stores/toast'
  import { archiveChats, markChatsRead } from './chatTriage'

  interface Props {
    // Runs after Archive all and after its Undo.
    onArchived: () => void
  }

  let { onArchived }: Props = $props()

  let busy = $state(false)

  async function withLowChats(action: (chats: ChatItem[]) => Promise<unknown>) {
    if (busy) return
    busy = true
    try {
      const chats = await chatList.lowChats()
      if (chats.length > 0) await action(chats)
    } catch (err) {
      console.error('Failed to load low priority chats:', err)
      toasts.error($_('chat.stateChangeFailed'))
    } finally {
      busy = false
    }
  }

  const archiveAll = () => withLowChats(async (chats) => {
    if (await archiveChats(chats, onArchived)) onArchived()
  })
  const markAllRead = () => withLowChats((chats) => markChatsRead(chats))
</script>

{#snippet action(icon: string, label: string, onclick: () => void)}
  <button class="p-1.5 rounded-md hover:bg-muted disabled:opacity-50" title={label} aria-label={label} disabled={busy} {onclick}>
    <Icon {icon} class="w-4 h-4" />
  </button>
{/snippet}

<div class="flex items-center w-[calc(100%-0.75rem)] mx-1.5 mb-1 rounded-lg text-fg-tertiary">
  <div class="flex flex-1 min-w-0 items-center gap-1.5 px-3 py-2">
    <Icon icon="lucide:newspaper" class="w-4 h-4 shrink-0" />
    <span class="truncate text-meta font-normal">{$_('chat.lowPriorityGroup', { values: { count: chatList.total } })}</span>
  </div>
  <div class="flex items-center gap-0.5 pr-1.5 shrink-0">
    {@render action('lucide:mails', $_('chat.markAllLowRead'), markAllRead)}
    {@render action('lucide:archive', $_('chat.archiveAllLow'), archiveAll)}
  </div>
</div>
