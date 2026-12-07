<script lang="ts">
	import '../app.css';
	import GemSprite from '$lib/components/GemSprite.svelte';

	let { children } = $props();
</script>

<GemSprite />
{@render children()}
