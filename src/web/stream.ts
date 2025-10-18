const observer = new MutationObserver((mutations) => {
  for (const mutation of mutations) {
    if (mutation.addedNodes.length > 0) {
      for (const node of mutation.addedNodes) {
        const elem = node;
        if (!(elem instanceof HTMLElement)) {
          return;
        }
        const slot = elem.getAttribute("slot");
        if (!slot) {
          return;
        }
        document.querySelectorAll(`slot[name=${slot}]`).forEach((target) => {
          const fallback = target.children[0] as HTMLElement;
          fallback.setAttribute("data-state", "invisible");
          fallback.addEventListener("animationend", () => {
            target.replaceWith(elem);
            elem.setAttribute("data-state", "visible");
          });
        });
      }
    }
  }
});

observer.observe(document.body, { childList: true });
window.addEventListener("DOMContentLoaded", () => {
  observer.disconnect();
});
