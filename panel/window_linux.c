// Loads GTK 3 and WebKitGTK at runtime with dlopen so the panel binary keeps
// working (falling back to the browser) on systems without those libraries.
#include "window_linux.h"

#include <dlfcn.h>
#include <stddef.h>

static void *gtk_lib = NULL;
static void *gobject_lib = NULL;
static void *glib_lib = NULL;
static void *webkit_lib = NULL;
static void *g_window = NULL;

typedef int (*gtk_init_check_fn)(int *, char ***);
typedef void *(*gtk_window_new_fn)(int);
typedef void (*gtk_window_set_title_fn)(void *, const char *);
typedef void (*gtk_window_set_default_size_fn)(void *, int, int);
typedef void (*gtk_window_set_position_fn)(void *, int);
typedef void (*gtk_container_add_fn)(void *, void *);
typedef void (*gtk_widget_show_all_fn)(void *);
typedef void (*gtk_window_present_fn)(void *);
typedef void (*gtk_window_deiconify_fn)(void *);
typedef int (*gtk_window_set_icon_from_file_fn)(void *, const char *, void **);
typedef void (*gtk_main_fn)(void);
typedef void (*gtk_main_quit_fn)(void);
typedef void *(*webkit_web_view_new_fn)(void);
typedef void (*webkit_web_view_load_uri_fn)(void *, const char *);
typedef unsigned long (*g_signal_connect_data_fn)(void *, const char *, void (*)(void), void *, void *, int);
typedef unsigned int (*g_idle_add_fn)(int (*)(void *), void *);

static gtk_init_check_fn p_gtk_init_check = NULL;
static gtk_window_new_fn p_gtk_window_new = NULL;
static gtk_window_set_title_fn p_gtk_window_set_title = NULL;
static gtk_window_set_default_size_fn p_gtk_window_set_default_size = NULL;
static gtk_window_set_position_fn p_gtk_window_set_position = NULL;
static gtk_container_add_fn p_gtk_container_add = NULL;
static gtk_widget_show_all_fn p_gtk_widget_show_all = NULL;
static gtk_window_present_fn p_gtk_window_present = NULL;
static gtk_window_deiconify_fn p_gtk_window_deiconify = NULL;
static gtk_window_set_icon_from_file_fn p_gtk_window_set_icon_from_file = NULL;
static gtk_main_fn p_gtk_main = NULL;
static gtk_main_quit_fn p_gtk_main_quit = NULL;
static webkit_web_view_new_fn p_webkit_web_view_new = NULL;
static webkit_web_view_load_uri_fn p_webkit_web_view_load_uri = NULL;
static g_signal_connect_data_fn p_g_signal_connect_data = NULL;
static g_idle_add_fn p_g_idle_add = NULL;

static void on_destroy(void *widget, void *data) {
    (void)widget;
    (void)data;
    g_window = NULL;
    if (p_gtk_main_quit != NULL) {
        p_gtk_main_quit();
    }
}

static int focus_cb(void *data) {
    (void)data;
    if (g_window != NULL) {
        p_gtk_window_deiconify(g_window);
        p_gtk_window_present(g_window);
    }
    return 0;
}

static int load_gtk_symbols(void) {
    p_gtk_init_check = (gtk_init_check_fn)dlsym(gtk_lib, "gtk_init_check");
    p_gtk_window_new = (gtk_window_new_fn)dlsym(gtk_lib, "gtk_window_new");
    p_gtk_window_set_title = (gtk_window_set_title_fn)dlsym(gtk_lib, "gtk_window_set_title");
    p_gtk_window_set_default_size = (gtk_window_set_default_size_fn)dlsym(gtk_lib, "gtk_window_set_default_size");
    p_gtk_window_set_position = (gtk_window_set_position_fn)dlsym(gtk_lib, "gtk_window_set_position");
    p_gtk_container_add = (gtk_container_add_fn)dlsym(gtk_lib, "gtk_container_add");
    p_gtk_widget_show_all = (gtk_widget_show_all_fn)dlsym(gtk_lib, "gtk_widget_show_all");
    p_gtk_window_present = (gtk_window_present_fn)dlsym(gtk_lib, "gtk_window_present");
    p_gtk_window_deiconify = (gtk_window_deiconify_fn)dlsym(gtk_lib, "gtk_window_deiconify");
    p_gtk_window_set_icon_from_file = (gtk_window_set_icon_from_file_fn)dlsym(gtk_lib, "gtk_window_set_icon_from_file");
    p_gtk_main = (gtk_main_fn)dlsym(gtk_lib, "gtk_main");
    p_gtk_main_quit = (gtk_main_quit_fn)dlsym(gtk_lib, "gtk_main_quit");
    p_g_signal_connect_data = (g_signal_connect_data_fn)dlsym(gobject_lib, "g_signal_connect_data");
    p_g_idle_add = (g_idle_add_fn)dlsym(glib_lib, "g_idle_add");
    return p_gtk_init_check != NULL && p_gtk_window_new != NULL && p_gtk_window_set_title != NULL &&
           p_gtk_window_set_default_size != NULL && p_gtk_window_set_position != NULL &&
           p_gtk_container_add != NULL && p_gtk_widget_show_all != NULL &&
           p_gtk_window_present != NULL && p_gtk_window_deiconify != NULL &&
           p_gtk_main != NULL && p_gtk_main_quit != NULL &&
           p_g_signal_connect_data != NULL && p_g_idle_add != NULL;
}

static int load_webkit_symbols(void) {
    p_webkit_web_view_new = (webkit_web_view_new_fn)dlsym(webkit_lib, "webkit_web_view_new");
    p_webkit_web_view_load_uri = (webkit_web_view_load_uri_fn)dlsym(webkit_lib, "webkit_web_view_load_uri");
    return p_webkit_web_view_new != NULL && p_webkit_web_view_load_uri != NULL;
}

int lasthop_linux_open(const char *url, const char *title, const char *icon_path, int width, int height) {
    if (gtk_lib != NULL) {
        return -1;
    }
    gtk_lib = dlopen("libgtk-3.so.0", RTLD_NOW | RTLD_GLOBAL);
    if (gtk_lib == NULL) {
        return -1;
    }
    gobject_lib = dlopen("libgobject-2.0.so.0", RTLD_NOW | RTLD_GLOBAL);
    glib_lib = dlopen("libglib-2.0.so.0", RTLD_NOW | RTLD_GLOBAL);
    if (gobject_lib == NULL || glib_lib == NULL) {
        return -1;
    }
    webkit_lib = dlopen("libwebkit2gtk-4.1.so.0", RTLD_NOW | RTLD_GLOBAL);
    if (webkit_lib == NULL) {
        webkit_lib = dlopen("libwebkit2gtk-4.0.so.0", RTLD_NOW | RTLD_GLOBAL);
    }
    if (webkit_lib == NULL) {
        return -1;
    }
    if (!load_gtk_symbols() || !load_webkit_symbols()) {
        return -1;
    }
    int argc = 1;
    char *args[] = {"lasthop-panel", NULL};
    char **argv = args;
    if (!p_gtk_init_check(&argc, &argv)) {
        return -1;
    }

    void *win = p_gtk_window_new(0); // GTK_WINDOW_TOPLEVEL
    if (win == NULL) {
        return -1;
    }
    p_gtk_window_set_title(win, title);
    p_gtk_window_set_default_size(win, width, height);
    p_gtk_window_set_position(win, 1); // GTK_WIN_POS_CENTER
    if (icon_path != NULL && icon_path[0] != '\0' && p_gtk_window_set_icon_from_file != NULL) {
        p_gtk_window_set_icon_from_file(win, icon_path, NULL);
    }

    void *web = p_webkit_web_view_new();
    if (web == NULL) {
        return -1;
    }
    p_gtk_container_add(win, web);
    p_g_signal_connect_data(win, "destroy", (void (*)(void))on_destroy, NULL, NULL, 0);
    p_gtk_widget_show_all(win);
    g_window = win;
    p_webkit_web_view_load_uri(web, url);
    return 0;
}

void lasthop_linux_run(void) {
    if (p_gtk_main != NULL) {
        p_gtk_main();
    }
}

void lasthop_linux_focus(void) {
    if (p_g_idle_add != NULL) {
        p_g_idle_add(focus_cb, NULL);
    }
}
