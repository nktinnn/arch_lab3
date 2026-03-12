document.addEventListener('DOMContentLoaded', function () {
    const syncForm = document.getElementById('sync-form');
    const reportForm = document.getElementById('report-form');

    if (syncForm) {
        syncForm.addEventListener('submit', async function (e) {
            e.preventDefault();

            const startDate = document.getElementById('start-date').value;
            const endDate = document.getElementById('end-date').value;
            const currencies = document.getElementById('sync-currencies').value;

            const response = await fetch('/api/sync', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ startDate, endDate, currencies })
            });

            if (!response.ok) {
                const message = await response.text();
                alert(message || 'Sync failed');
                return;
            }

            const result = await response.json();
            alert(result.message);
        });
    }

    if (reportForm) {
        reportForm.addEventListener('submit', async function (e) {
            e.preventDefault();

            const startDate = document.getElementById('report-start-date').value;
            const endDate = document.getElementById('report-end-date').value;
            const currencies = document.getElementById('currencies').value;

            const params = new URLSearchParams({
                startDate,
                endDate,
                currencies
            });

            const response = await fetch(`/api/report?${params.toString()}`);
            if (!response.ok) {
                const message = await response.text();
                alert(message || 'Report request failed');
                return;
            }

            const report = await response.json();
            displayReport(report);
        });
    }

    function displayReport(report) {
        const reportDiv = document.getElementById('report');
        reportDiv.innerHTML = '';

        for (const [currency, data] of Object.entries(report)) {
            const currencyDiv = document.createElement('div');
            currencyDiv.innerHTML = `
                <h3>${currency}</h3>
                <p><strong>Min:</strong> ${data.min}</p>
                <p><strong>Max:</strong> ${data.max}</p>
                <p><strong>Avg:</strong> ${Number(data.avg).toFixed(4)}</p>
            `;
            reportDiv.appendChild(currencyDiv);
        }
    }
});
