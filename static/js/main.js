document.addEventListener('DOMContentLoaded', function() {
    // Handle file preview for comment form
    const commentFileInput = document.getElementById('comment-file');
    const commentPreview = document.getElementById('comment-file-preview');
    
    if (commentFileInput && commentPreview) {
        commentFileInput.addEventListener('change', function() {
            const file = this.files[0];
            if (!file) return;
            
            if (!file.type.match('image.*')) {
                alert('Please select an image file.');
                this.value = '';
                return;
            }
            
            const reader = new FileReader();
            
            reader.onload = function(e) {
                commentPreview.innerHTML = `
                    <img src="${e.target.result}" alt="Preview">
                    <button type="button" class="remove-image">×</button>
                `;
                commentPreview.style.display = 'block';
                
                commentPreview.querySelector('.remove-image').addEventListener('click', function() {
                    commentPreview.innerHTML = '';
                    commentPreview.style.display = 'none';
                    commentFileInput.value = '';
                });
            };
            
            reader.readAsDataURL(file);
        });
    }
    
    // Form submission handling
    const forms = document.querySelectorAll('form');
    forms.forEach(form => {
        form.addEventListener('submit', async function(e) {
            e.preventDefault();
            
            const formData = new FormData(form);
            const submitButton = form.querySelector('button[type="submit"]');
            const originalText = submitButton.textContent;
            
            try {
                submitButton.disabled = true;
                submitButton.textContent = 'Posting...';
                
                const response = await fetch(form.action, {
                    method: form.method,
                    body: formData
                });
                
                if (response.redirected) {
                    window.location.href = response.url;
                } else if (!response.ok) {
                    throw new Error('Network response was not ok');
                }
            } catch (error) {
                console.error('Error:', error);
                alert('There was an error submitting your post. Please try again.');
            } finally {
                submitButton.disabled = false;
                submitButton.textContent = originalText;
            }
        });
    });
});