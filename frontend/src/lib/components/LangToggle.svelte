<script lang="ts">
	import { lang, setLang } from '$lib/i18n';
</script>

<div
	class="inline-flex items-center rounded-md bg-[#0B1B15] border border-white/15 p-0.5 text-[11px] font-semibold"
	role="group"
	aria-label="Language switcher"
>
	<button
		type="button"
		onclick={() => setLang('id')}
		class="px-2 py-0.5 rounded transition cursor-pointer
		{$lang === 'id' ? 'bg-amber-400 text-[#121814]' : 'text-zinc-400 hover:text-zinc-200'}"
	>
		ID
	</button>
	<button
		type="button"
		onclick={() => setLang('en')}
		class="px-2 py-0.5 rounded transition cursor-pointer
		{$lang === 'en' ? 'bg-amber-400 text-[#121814]' : 'text-zinc-400 hover:text-zinc-200'}"
	>
		EN
	</button>
</div>
