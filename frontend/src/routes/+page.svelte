<script lang="ts">
	import '../app.css';
	import { authStore } from '$lib/stores';
	import { goto } from '$app/navigation';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { resolve } from '$app/paths';

	$effect(() => {
		if (authStore.loggedUser !== null) {
			goto(resolve('/app'));
		} else {
			goto(resolve('/login'));
		}
	});
</script>

<Pageloader></Pageloader>
