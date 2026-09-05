<script lang="ts">
	import '../app.css';
	import GlobalState from '$lib/shared.svelte';
	import { goto } from '$app/navigation';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { resolve } from '$app/paths';

	$effect(() => {
		if (GlobalState.loggedUser !== null) {
			goto(resolve('/app'));
		} else {
			goto(resolve('/login'));
		}
	});
</script>

<Pageloader></Pageloader>
