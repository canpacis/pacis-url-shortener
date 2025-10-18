import Alpine from "alpinejs";
import Cookies from "cookies-js";
import PocketBase, { type AuthRecord, BaseAuthStore } from "pocketbase";

class CookieAuthStore extends BaseAuthStore {
  save(token: string, model: AuthRecord) {
    Cookies.set("token", token);
    Cookies.set("model", btoa(JSON.stringify(model)));
  }
  get token(): string {
    return Cookies.get("token");
  }
  get record(): AuthRecord {
    const model = Cookies.get("model");
    if (model.length === 0) {
      return null;
    }
    return JSON.parse(atob(model)) as AuthRecord;
  }
  get isValid(): boolean {
    return this.record !== null;
  }
  clear(): void {
    Cookies.expire("token");
    Cookies.expire("model");
  }
}

const pb = new PocketBase("http://localhost:8090", new CookieAuthStore());

Alpine.data("login", () => ({
  email: "",
  password: "",
  async login() {
    try {
      await pb.collection("users").authWithPassword(
        this.email,
        this.password,
      );
      location.replace("/");
    } catch (error) {
      console.log("failed to log in", error);
    }
  },
}));

Alpine.data("auth", () => ({
  get record(): AuthRecord {
    return pb.authStore.record;
  },
  logout() {
    pb.authStore.clear();
    location.replace("/login");
  },
}));

document.querySelectorAll("a").forEach((element) => {
  element.addEventListener("click", (e) => {
    const target = e.target;
    if (!(target instanceof HTMLElement)) {
      return;
    }
    const href = target.getAttribute("href");
    if (!href) {
      return;
    }

    e.preventDefault();
    console.log(e, document.startViewTransition);
    if (!document.startViewTransition) {
      return window.location.replace(href);
    }
    document.startViewTransition(() => {
      window.location.replace(href);
    });
  });
});

Alpine.start();
