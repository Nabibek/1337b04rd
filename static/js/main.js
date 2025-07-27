document.addEventListener("DOMContentLoaded", () => {
    console.log("✅ main.js loaded");

    const timers = document.querySelectorAll('.post-timer');

    timers.forEach(timerSpan => {
        const createdAt = parseInt(timerSpan.dataset.createdAt, 10);
        const lastCommentedAtRaw = timerSpan.dataset.lastCommentedAt;
        const lastCommentedAt = lastCommentedAtRaw ? parseInt(lastCommentedAtRaw, 10) : NaN;

        if (isNaN(createdAt)) {
            console.warn("⚠️ Invalid or missing createdAt for timerSpan:", timerSpan);
            return;
        }

        const hasComments = !isNaN(lastCommentedAt) && lastCommentedAt > 0;
        const expirationSeconds = hasComments ? 900 : 600; // 15 min or 10 min

        const referenceTime = hasComments ? lastCommentedAt : createdAt;
        const post = timerSpan.closest('.post, .post-detail');

        function update() {
            const now = Math.floor(Date.now() / 1000);
            const remaining = (referenceTime + expirationSeconds) - now;

            if (remaining <= 0) {
                if (post) {
                    post.style.transition = 'opacity 0.5s';
                    post.style.opacity = '0';
                    setTimeout(() => post.remove(), 500);
                }
                return;
            }

            const minutes = Math.floor(remaining / 60);
            const seconds = remaining % 60;
            timerSpan.textContent = `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;

            if (remaining <= 60) {
                timerSpan.style.color = 'red';
                timerSpan.style.fontWeight = 'bold';
            }
        }

        update();
        setInterval(update, 1000);
    });
});
