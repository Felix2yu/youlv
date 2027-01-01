<script lang="ts">
  // 根路径没有内容：布局的 effect 会立刻把人送回上次停着的页面（或时间轴）。
  // 在那之前给个占位，避免闪一片空白。
  import Spinner from '../lib/components/Spinner.svelte';
</script>

<div class="py-16">
  <Spinner />
</div>
