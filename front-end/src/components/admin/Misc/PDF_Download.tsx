export async function downloadOrderPDF(orderId: string, userName: string) {
  try {
    const response = await fetch(`/api/orders/${orderId}/pdf`);

    if (!response.ok) {
      throw new Error("Failed to fetch PDF");
    }

    const blob = await response.blob();
    const url = URL.createObjectURL(blob);

    const link = document.createElement("a");
    link.href = url;
    link.download = `${userName}_order_${orderId}.pdf`;
    link.click();

    URL.revokeObjectURL(url);
  } catch (err) {
    console.error(err);
    alert("Could not download PDF.");
  }
}

export async function downloadPdf(url: string, filename: string) {
  try {
    const response = await fetch(url);
    if (!response.ok) throw new Error("Failed to download PDF");

    const blob = await response.blob();
    const link = document.createElement("a");
    link.href = URL.createObjectURL(blob);
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(link.href);

  } catch (err) {
    console.error(err);
    alert("Could not download PDF.");
  }
}


