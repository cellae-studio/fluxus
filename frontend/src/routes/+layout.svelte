<script lang="ts">
	import '../app.css';
	import favicon from '#lib/assets/fluxus.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<title>fluxus</title>
	<link rel="icon" type="image/svg+xml" href={favicon} />
</svelte:head>

{@render children()}
