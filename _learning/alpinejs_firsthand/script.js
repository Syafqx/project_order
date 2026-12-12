document.addEventListener('alpine:init', () => {
    Alpine.data('counter', () => ({
        count1: 0,
        count2: 200,
    }));
});