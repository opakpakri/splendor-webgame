<script lang="ts">
	import type { GemColor } from '$lib/stores/game';

	interface Props {
		gem: GemColor | 'crown';
		size?: number;
		class?: string;
	}

	let { gem, size = 20, class: className = '' }: Props = $props();
	const symbolId = $derived(gem === 'crown' ? '#icon-crown' : `#gem-${gem}`);
</script>

<svg width={size} height={size} class="inline-block shrink-0 {className}" aria-hidden="true">
	<use href={symbolId} />
</svg>
