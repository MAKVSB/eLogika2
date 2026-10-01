<script lang="ts">
	import type { ErrorKind } from '$lib/errors/error-pages';

	let { kind }: { kind: ErrorKind } = $props();
</script>

<svg
	viewBox="0 0 240 190"
	fill="none"
	xmlns="http://www.w3.org/2000/svg"
	aria-hidden="true"
	role="presentation"
	class="mx-auto h-auto w-full max-w-72"
>
	{#if kind === 'notFound'}
		<rect
			x="20"
			y="24"
			width="200"
			height="132"
			rx="14"
			class="fill-card stroke-border"
			stroke-width="2"
		/>
		<path d="M20 54h200" class="stroke-border" stroke-width="2" />
		<circle cx="38" cy="39" r="4" class="fill-destructive/70" />
		<circle cx="52" cy="39" r="4" class="fill-amber-500/70" />
		<circle cx="66" cy="39" r="4" class="fill-emerald-500/70" />
		<rect
			x="84"
			y="31"
			width="120"
			height="16"
			rx="8"
			class="fill-muted stroke-border"
			stroke-width="1.5"
		/>
		<path
			d="M94 39h6m-3-3 3 3-3 3"
			class="stroke-muted-foreground"
			stroke-width="1.5"
			stroke-linecap="round"
			stroke-linejoin="round"
		/>
		<rect x="106" y="36" width="70" height="6" rx="3" class="fill-muted-foreground/35" />
		<text
			x="112"
			y="118"
			text-anchor="middle"
			class="fill-foreground"
			font-size="44"
			font-weight="800"
			font-family="ui-monospace, monospace">404</text
		>
		<path
			d="M150 86h34l10 10v30h-44z"
			class="stroke-muted-foreground/60"
			stroke-width="2"
			stroke-dasharray="5 4"
			stroke-linejoin="round"
		/>
		<path
			d="M184 86v10h10"
			class="stroke-muted-foreground/60"
			stroke-width="2"
			stroke-linejoin="round"
		/>
		<circle cx="176" cy="132" r="20" class="fill-background stroke-foreground" stroke-width="3" />
		<path d="M191 147l13 13" class="stroke-foreground" stroke-width="4" stroke-linecap="round" />
		<path
			d="M168 132h16M176 124v16"
			class="stroke-foreground/70"
			stroke-width="3"
			stroke-linecap="round"
		/>
	{:else if kind === 'forbidden'}
		<path
			d="M120 20l52 18v44c0 34-22 60-52 72-30-12-52-38-52-72V38z"
			class="fill-primary/10 stroke-primary"
			stroke-width="2.5"
			stroke-linejoin="round"
		/>
		<rect
			x="94"
			y="98"
			width="52"
			height="40"
			rx="9"
			class="fill-card stroke-foreground"
			stroke-width="3"
		/>
		<path
			d="M104 98V86a16 16 0 0 1 32 0v12"
			class="stroke-foreground"
			stroke-width="3"
			stroke-linecap="round"
		/>
		<circle cx="120" cy="114" r="5" class="fill-foreground" />
		<path d="M120 119v9" class="stroke-foreground" stroke-width="3" stroke-linecap="round" />
		<text
			x="120"
			y="66"
			text-anchor="middle"
			class="fill-primary"
			font-size="24"
			font-weight="800"
			font-family="ui-monospace, monospace">403</text
		>
	{:else if kind === 'unauthorized'}
		<rect
			x="26"
			y="42"
			width="188"
			height="112"
			rx="14"
			class="fill-card stroke-border"
			stroke-width="2"
		/>
		<rect x="26" y="42" width="188" height="24" rx="14" class="fill-primary/15" />
		<path d="M26 66h188" class="stroke-border" stroke-width="2" />
		<circle cx="60" cy="100" r="18" class="fill-muted stroke-border" stroke-width="2" />
		<circle cx="60" cy="94" r="6" class="fill-muted-foreground/50" />
		<path d="M50 112a10 10 0 0 1 20 0z" class="fill-muted-foreground/50" />
		<rect x="92" y="88" width="100" height="8" rx="4" class="fill-muted-foreground/30" />
		<rect x="92" y="104" width="70" height="8" rx="4" class="fill-muted-foreground/30" />
		<rect x="92" y="120" width="46" height="8" rx="4" class="fill-muted-foreground/30" />
		<text
			x="182"
			y="118"
			text-anchor="middle"
			class="fill-foreground/80"
			font-size="52"
			font-weight="800"
			font-family="ui-monospace, monospace">?</text
		>
		<rect x="92" y="136" width="3" height="12" rx="1.5" class="fill-primary animate-pulse" />
	{:else}
		<rect
			x="52"
			y="74"
			width="136"
			height="92"
			rx="12"
			class="fill-card stroke-border"
			stroke-width="2"
		/>
		<rect
			x="64"
			y="86"
			width="112"
			height="20"
			rx="6"
			class="fill-muted stroke-border"
			stroke-width="1.5"
		/>
		<rect
			x="64"
			y="110"
			width="112"
			height="20"
			rx="6"
			class="fill-muted stroke-border"
			stroke-width="1.5"
		/>
		<rect
			x="64"
			y="134"
			width="112"
			height="20"
			rx="6"
			class="fill-muted stroke-border"
			stroke-width="1.5"
		/>
		<circle cx="76" cy="96" r="3.5" class="fill-emerald-500" />
		<circle cx="76" cy="120" r="3.5" class="fill-emerald-500" />
		<circle cx="76" cy="144" r="3.5" class="fill-destructive animate-pulse" />
		<rect x="88" y="93" width="46" height="6" rx="3" class="fill-muted-foreground/30" />
		<rect x="88" y="117" width="34" height="6" rx="3" class="fill-muted-foreground/30" />
		<rect x="88" y="141" width="58" height="6" rx="3" class="fill-muted-foreground/30" />
		<!-- smoke -->
		<circle cx="100" cy="52" r="12" class="fill-muted-foreground/25" />
		<circle cx="124" cy="38" r="16" class="fill-muted-foreground/20" />
		<circle cx="152" cy="54" r="10" class="fill-muted-foreground/25" />
		<text
			x="120"
			y="68"
			text-anchor="middle"
			class="fill-destructive/90"
			font-size="22"
			font-weight="800"
			font-family="ui-monospace, monospace">500</text
		>
	{/if}
</svg>
