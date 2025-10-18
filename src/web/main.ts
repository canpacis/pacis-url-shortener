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
  error: "",
  async login() {
    try {
      await pb.collection("users").authWithPassword(
        this.email,
        this.password,
      );
      location.replace("/");
    } catch (error) {
      if (error instanceof Error) {
        this.error = error.message;
      } else {
        this.error = String(error);
      }
    }
  },
}));

Alpine.data("signup", () => ({
  fullname: "",
  email: "",
  password: "",
  error: "",
  async signup() {
    try {
      await pb.collection("users").create({
        email: this.email,
        name: this.fullname,
        password: this.password,
        passwordConfirm: this.password,
      });
      location.replace("/login");
    } catch (error) {
      if (error instanceof Error) {
        this.error = error.message;
      } else {
        this.error = String(error);
      }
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

Alpine.store("urls", []);

Alpine.data("urls", () => ({
  url: "",
  error: "",
  async shorten() {
    if (!pb.authStore.record) {
      return;
    }
    try {
      const collection = pb.collection("urls");
      const record = await collection.create({
        original: this.url,
        owner: pb.authStore.record.id,
      });
      this.url = "";
      this.error = "";
      (Alpine.store("urls") as unknown[]).push({
        original: record.original,
        short: `http://localhost:8090/s/${record.key}`,
      });
    } catch (error) {
      if (error instanceof Error) {
        this.error = error.message;
      } else {
        this.error = String(error);
      }
    }
  },
}));

Alpine.store("colorScheme", {
  get value(): "dark" | "light" {
    const value = Cookies.get("pacis_color_scheme");
    switch (value) {
      case "dark":
      case "light":
        return value;
      default:
        return "light";
    }
  },
  toggle(this: { value: "dark" | "light" }) {
    document.body.classList.remove(this.value);
    if (this.value === "dark") {
      Cookies.set("pacis_color_scheme", "light");
    } else {
      Cookies.set("pacis_color_scheme", "dark");
    }
    document.body.classList.add(this.value);
  },
});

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
