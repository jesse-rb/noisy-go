<script>
    let data = "";
    refresh();

    async function refresh() {
        const path = "/api/noisy/random_string";
        const result = await fetch(path);
        const json = await result.json();
        data = json.data ?? "";
        console.log(json.data);
    }
</script>

<div>
    <button on:click={() => refresh()}>refresh</button>
    <p>{data}</p>
</div>
