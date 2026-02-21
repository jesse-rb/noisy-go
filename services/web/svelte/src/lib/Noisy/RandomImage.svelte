<script>
    let imgSrcInvalidator = new Date().getTime();
    refresh();

    async function refresh() {
        imgSrcInvalidator = new Date().getTime();
    }
</script>

<div>
    <button on:click={() => refresh()}>refresh</button>
    <img
        src="/api/noisy/random_image?{imgSrcInvalidator}"
        alt="random pixels"
    />
</div>

<style>
    img {
        width: 100%;
        max-width: 500px;
        image-rendering: pixelated;
    }
</style>
