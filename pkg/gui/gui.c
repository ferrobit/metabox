//go:build linux

#include <dlfcn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include "gui.h"

#define GDK_BUTTON_PRESS 4
#define GDK_2BUTTON_PRESS 5
#define GTK_WINDOW_TOPLEVEL 0
#define GDK_WINDOW_STATE_MAXIMIZED 4
#define GTK_FILE_CHOOSER_ACTION_OPEN 0
#define GTK_FILE_CHOOSER_ACTION_SELECT_FOLDER 2
#define GTK_RESPONSE_ACCEPT -3

typedef struct {
    int type;
    void *window;
    int8_t send_event;
    uint32_t time;
    double x;
    double y;
    double *axes;
    unsigned int state;
    unsigned int button;
    void *device;
    double x_root;
    double y_root;
} metabox_button_event;

typedef struct {
    int type;
    void *window;
    int8_t send_event;
    uint32_t time;
    double x;
    double y;
    double *axes;
    unsigned int state;
    int16_t is_hint;
    void *device;
    double x_root;
    double y_root;
} metabox_motion_event;

typedef struct {
    int type;
    void *window;
    int8_t send_event;
    unsigned int changed_mask;
    unsigned int new_window_state;
} metabox_window_state_event;

typedef void (*callback_func)(void);

static struct {
    int (*gtk_init_check)(int *, char ***);
    void *(*gtk_window_new)(int);
    void (*gtk_window_set_title)(void *, const char *);
    void (*gtk_window_set_default_size)(void *, int, int);
    void (*gtk_window_move)(void *, int, int);
    void (*gtk_window_get_size)(void *, int *, int *);
    void (*gtk_window_get_position)(void *, int *, int *);
    void (*gtk_window_set_decorated)(void *, int);
    void (*gtk_window_set_titlebar)(void *, void *);
    void *(*gtk_fixed_new)(void);
    void *(*gdk_display_get_default)(void);
    const char *(*g_type_name_from_instance)(void *);
    void (*gtk_window_maximize)(void *);
    void (*gtk_window_unmaximize)(void *);
    void (*gtk_window_iconify)(void *);
    void (*gtk_window_close)(void *);
    void (*gtk_window_begin_move_drag)(void *, int, int, int, uint32_t);
    void (*gtk_window_begin_resize_drag)(void *, int, int, int, int, uint32_t);
    void (*gtk_container_add)(void *, void *);
    void (*gtk_widget_show_all)(void *);
    void (*gtk_main)(void);
    void (*gtk_main_quit)(void);
    unsigned long (*g_signal_connect_data)(void *, const char *, callback_func, void *, void *, int);
    void (*g_set_prgname)(const char *);
    void (*g_free)(void *);
    void (*g_object_unref)(void *);
    unsigned int (*g_idle_add)(int (*)(void *), void *);
    void *(*gtk_file_chooser_native_new)(const char *, void *, int, const char *, const char *);
    int (*gtk_native_dialog_run)(void *);
    int (*gtk_file_chooser_set_current_folder)(void *, const char *);
    char *(*gtk_file_chooser_get_filename)(void *);
    void *(*gdk_pixbuf_loader_new)(void);
    int (*gdk_pixbuf_loader_write)(void *, const void *, unsigned long, void **);
    int (*gdk_pixbuf_loader_close)(void *, void **);
    void *(*gdk_pixbuf_loader_get_pixbuf)(void *);
    void (*gtk_window_set_icon)(void *, void *);
    void (*gtk_window_set_default_icon)(void *);
    void *(*webkit_user_content_manager_new)(void);
    int (*webkit_user_content_manager_register_script_message_handler)(void *, const char *);
    void (*webkit_user_content_manager_add_script)(void *, void *);
    void *(*webkit_user_script_new)(const char *, int, int, const char *const *, const char *const *);
    void (*webkit_user_script_unref)(void *);
    void *(*webkit_web_view_new_with_user_content_manager)(void *);
    void (*webkit_web_view_load_uri)(void *, const char *);
    void (*webkit_web_view_run_javascript)(void *, const char *, void *, void *, void *);
    void *(*webkit_javascript_result_get_js_value)(void *);
    char *(*jsc_value_to_string)(void *);
} api;

static struct {
    void *window;
    void *view;
    char region[16];
    int wayland;
    int pending;
    int hold;
    int button;
    double x_root;
    double y_root;
    metabox_geometry geometry;
    metabox_geometry previous;
} state;

static const char *libraries[] = {"libwebkit2gtk-4.1.so.0", "libwebkit2gtk-4.0.so.37"};

static const char *script =
    "window.metaboxGui = {"
    "post: (message) => window.webkit.messageHandlers.metabox.postMessage(message),"
    "maximized: false, listeners: [],"
    "onState(maximized) { this.maximized = !!maximized;"
    " for (const listener of this.listeners) { listener(this.maximized); } },"
    "pathResolve: null,"
    "choosePath(kind, start) { return new Promise((resolve) => {"
    " if (this.pathResolve) { this.pathResolve(null); }"
    " this.pathResolve = resolve; this.post(kind + ':' + (start || '')); }); },"
    "chooseFolder(start) { return this.choosePath('folder', start); },"
    "chooseFile(start) { return this.choosePath('file', start); },"
    "onPath(path) { const resolve = this.pathResolve; this.pathResolve = null;"
    " if (resolve) { resolve(path); } } };";

#define LOAD(handle, name)                                                                         \
    if ((*(void **)&api.name = dlsym(handle, #name)) == NULL) {                                    \
        return "missing symbol " #name;                                                            \
    }

static int has_value(const char *name) {
    const char *value = getenv(name);
    return value && *value;
}

// NOTE: Keeps the page on the video card. A Wayland session gets a native Wayland window:
// through X11 the NVIDIA driver cannot hand frames over (blank window), and other drivers
// lose speed there. NVIDIA on Wayland needs explicit sync off, NVIDIA on X11 works only
// without the DMA-BUF renderer, that is on the CPU. Variables set by the user win.
static void choose_backend(void) {
    int nvidia = access("/proc/driver/nvidia/version", F_OK) == 0;
    setenv("GDK_BACKEND", has_value("WAYLAND_DISPLAY") ? "wayland" : "x11", 0);
    if (!nvidia) {
        return;
    }
    if (strncmp(getenv("GDK_BACKEND"), "wayland", 7) == 0) {
        setenv("__NV_DISABLE_EXPLICIT_SYNC", "1", 0);
    } else {
        setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1", 0);
    }
}

const char *metabox_gui_open(void) {
    choose_backend();
    setenv("GTK_USE_PORTAL", "1", 0);
    void *handle = NULL;
    for (size_t index = 0; index < sizeof(libraries) / sizeof(libraries[0]) && !handle; index++) {
        handle = dlopen(libraries[index], RTLD_NOW | RTLD_GLOBAL);
    }
    if (!handle) {
        return "WebKitGTK library is not installed (libwebkit2gtk-4.1)";
    }
    LOAD(handle, gtk_init_check);
    LOAD(handle, gtk_window_new);
    LOAD(handle, gtk_window_set_title);
    LOAD(handle, gtk_window_set_default_size);
    LOAD(handle, gtk_window_move);
    LOAD(handle, gtk_window_get_size);
    LOAD(handle, gtk_window_get_position);
    LOAD(handle, gtk_window_set_decorated);
    LOAD(handle, gtk_window_set_titlebar);
    LOAD(handle, gtk_fixed_new);
    LOAD(handle, gdk_display_get_default);
    LOAD(handle, g_type_name_from_instance);
    LOAD(handle, gtk_window_maximize);
    LOAD(handle, gtk_window_unmaximize);
    LOAD(handle, gtk_window_iconify);
    LOAD(handle, gtk_window_close);
    LOAD(handle, gtk_window_begin_move_drag);
    LOAD(handle, gtk_window_begin_resize_drag);
    LOAD(handle, gtk_container_add);
    LOAD(handle, gtk_widget_show_all);
    LOAD(handle, gtk_main);
    LOAD(handle, gtk_main_quit);
    LOAD(handle, g_signal_connect_data);
    LOAD(handle, g_set_prgname);
    LOAD(handle, g_free);
    LOAD(handle, g_object_unref);
    LOAD(handle, g_idle_add);
    LOAD(handle, gtk_file_chooser_native_new);
    LOAD(handle, gtk_native_dialog_run);
    LOAD(handle, gtk_file_chooser_set_current_folder);
    LOAD(handle, gtk_file_chooser_get_filename);
    LOAD(handle, gdk_pixbuf_loader_new);
    LOAD(handle, gdk_pixbuf_loader_write);
    LOAD(handle, gdk_pixbuf_loader_close);
    LOAD(handle, gdk_pixbuf_loader_get_pixbuf);
    LOAD(handle, gtk_window_set_icon);
    LOAD(handle, gtk_window_set_default_icon);
    LOAD(handle, webkit_user_content_manager_new);
    LOAD(handle, webkit_user_content_manager_register_script_message_handler);
    LOAD(handle, webkit_user_content_manager_add_script);
    LOAD(handle, webkit_user_script_new);
    LOAD(handle, webkit_user_script_unref);
    LOAD(handle, webkit_web_view_new_with_user_content_manager);
    LOAD(handle, webkit_web_view_load_uri);
    LOAD(handle, webkit_web_view_run_javascript);
    LOAD(handle, webkit_javascript_result_get_js_value);
    LOAD(handle, jsc_value_to_string);
    return NULL;
}

static void connect(void *instance, const char *signal, void *handler) {
    api.g_signal_connect_data(instance, signal, (callback_func)handler, NULL, NULL, 0);
}

static void push_state(void) {
    const char *source = state.geometry.maximized
                             ? "window.metaboxGui && metaboxGui.onState(true)"
                             : "window.metaboxGui && metaboxGui.onState(false)";
    api.webkit_web_view_run_javascript(state.view, source, NULL, NULL, NULL);
}

static char *json_string(const char *text) {
    size_t length = strlen(text);
    char *result = malloc(length * 6 + 3);
    if (!result) {
        return NULL;
    }
    char *target = result;
    *target++ = '"';
    for (const unsigned char *source = (const unsigned char *)text; *source; source++) {
        if (*source == '"' || *source == '\\') {
            *target++ = '\\';
            *target++ = (char)*source;
        } else if (*source < 0x20 || *source == 0x7f) {
            static const char digits[] = "0123456789abcdef";
            memcpy(target, "\\u00", 4);
            target[4] = digits[*source >> 4];
            target[5] = digits[*source & 15];
            target += 6;
        } else {
            *target++ = (char)*source;
        }
    }
    *target++ = '"';
    *target = 0;
    return result;
}

// NOTE: Shows the system dialog and answers the page with the chosen path or null.
// start is the folder to open the dialog in; it is freed here.
static void choose_path(char *start, int action, const char *title, const char *accept) {
    void *chooser = api.gtk_file_chooser_native_new(title, state.window, action, accept, "_Cancel");
    if (start && *start) {
        api.gtk_file_chooser_set_current_folder(chooser, start);
    }
    free(start);
    char *path = NULL;
    if (api.gtk_native_dialog_run(chooser) == GTK_RESPONSE_ACCEPT) {
        path = api.gtk_file_chooser_get_filename(chooser);
    }
    api.g_object_unref(chooser);
    char *value = path ? json_string(path) : NULL;
    if (path) {
        api.g_free(path);
    }
    const char *prefix = "window.metaboxGui && metaboxGui.onPath(";
    size_t size = strlen(prefix) + (value ? strlen(value) : 4) + 2;
    char *source = malloc(size);
    if (source) {
        snprintf(source, size, "%s%s)", prefix, value ? value : "null");
        api.webkit_web_view_run_javascript(state.view, source, NULL, NULL, NULL);
        free(source);
    }
    free(value);
}

static int choose_folder(void *data) {
    choose_path(data, GTK_FILE_CHOOSER_ACTION_SELECT_FOLDER, "Choose Folder", "_Select");
    return 0;
}

static int choose_file(void *data) {
    choose_path(data, GTK_FILE_CHOOSER_ACTION_OPEN, "Choose File", "_Open");
    return 0;
}

static void toggle_maximize(void) {
    if (state.geometry.maximized) {
        api.gtk_window_unmaximize(state.window);
    } else {
        api.gtk_window_maximize(state.window);
    }
}

static void on_message(void *manager, void *result, void *data) {
    (void)manager;
    (void)data;
    char *text = api.jsc_value_to_string(api.webkit_javascript_result_get_js_value(result));
    if (!text) {
        return;
    }
    if (strncmp(text, "region:", 7) == 0) {
        strncpy(state.region, text + 7, sizeof(state.region) - 1);
        state.region[sizeof(state.region) - 1] = 0;
    } else if (strcmp(text, "minimize") == 0) {
        api.gtk_window_iconify(state.window);
    } else if (strcmp(text, "maximize") == 0) {
        toggle_maximize();
    } else if (strcmp(text, "close") == 0) {
        api.gtk_window_close(state.window);
    } else if (strcmp(text, "state") == 0) {
        push_state();
    } else if (strncmp(text, "folder:", 7) == 0) {
        char *start = strdup(text + 7);
        if (start) {
            api.g_idle_add(choose_folder, start);
        }
    } else if (strncmp(text, "file:", 5) == 0) {
        char *start = strdup(text + 5);
        if (start) {
            api.g_idle_add(choose_file, start);
        }
    }
    api.g_free(text);
}

static int region_edge(const char *region) {
    static const char *edges[] = {"nw", "n", "ne", "w", "e", "sw", "s", "se"};
    for (int index = 0; index < 8; index++) {
        if (strcmp(region, edges[index]) == 0) {
            return index;
        }
    }
    return -1;
}

static int on_button_press(void *widget, metabox_button_event *event, void *data) {
    (void)widget;
    (void)data;
    if (event->button != 1) {
        return 0;
    }
    int edge = region_edge(state.region);
    if (edge >= 0 && !state.geometry.maximized) {
        if (event->type == GDK_BUTTON_PRESS) {
            api.gtk_window_begin_resize_drag(state.window, edge, (int)event->button,
                                             (int)event->x_root, (int)event->y_root, event->time);
        }
        return 1;
    }
    // NOTE: "hold" is a button of the title bar: the page gets the press and keeps its click, but
    // a press that moves farther than the drag threshold still moves the window.
    if (strcmp(state.region, "hold") == 0) {
        if (event->type == GDK_BUTTON_PRESS) {
            state.pending = 1;
            state.hold = 1;
            state.button = (int)event->button;
            state.x_root = event->x_root;
            state.y_root = event->y_root;
        }
        return 0;
    }
    if (strcmp(state.region, "drag") != 0) {
        return 0;
    }
    state.hold = 0;
    if (event->type == GDK_2BUTTON_PRESS) {
        state.pending = 0;
        toggle_maximize();
    } else if (event->type == GDK_BUTTON_PRESS) {
        state.pending = 1;
        state.button = (int)event->button;
        state.x_root = event->x_root;
        state.y_root = event->y_root;
    }
    return 1;
}

static int on_motion(void *widget, metabox_motion_event *event, void *data) {
    (void)widget;
    (void)data;
    if (!state.pending) {
        return 0;
    }
    double dx = event->x_root - state.x_root;
    double dy = event->y_root - state.y_root;
    if (dx * dx + dy * dy < 16) {
        return !state.hold;
    }
    state.pending = 0;
    api.gtk_window_begin_move_drag(state.window, state.button, (int)state.x_root, (int)state.y_root,
                                   event->time);
    return 1;
}

static int on_button_release(void *widget, metabox_button_event *event, void *data) {
    (void)widget;
    (void)event;
    (void)data;
    if (!state.pending) {
        return 0;
    }
    state.pending = 0;
    return !state.hold;
}

static int on_configure(void *widget, void *event, void *data) {
    (void)widget;
    (void)event;
    (void)data;
    if (!state.geometry.maximized) {
        state.previous = state.geometry;
        api.gtk_window_get_size(state.window, &state.geometry.width, &state.geometry.height);
        if (!state.wayland) {
            api.gtk_window_get_position(state.window, &state.geometry.x, &state.geometry.y);
        }
    }
    return 0;
}

static int on_window_state(void *widget, metabox_window_state_event *event, void *data) {
    (void)widget;
    (void)data;
    if (!(event->changed_mask & GDK_WINDOW_STATE_MAXIMIZED)) {
        return 0;
    }
    int maximized = (event->new_window_state & GDK_WINDOW_STATE_MAXIMIZED) != 0;
    if (maximized && !state.geometry.maximized && state.previous.width > 0) {
        state.geometry = state.previous;
    }
    state.geometry.maximized = maximized;
    push_state();
    return 0;
}

static void on_destroy(void *widget, void *data) {
    (void)widget;
    (void)data;
    api.gtk_main_quit();
}

static int is_wayland(void) {
    void *display = api.gdk_display_get_default();
    return display && strcmp(api.g_type_name_from_instance(display), "GdkWaylandDisplay") == 0;
}

static void set_icon(const void *icon, unsigned long icon_size) {
    if (!icon || icon_size == 0) {
        return;
    }
    void *loader = api.gdk_pixbuf_loader_new();
    if (api.gdk_pixbuf_loader_write(loader, icon, icon_size, NULL) &&
        api.gdk_pixbuf_loader_close(loader, NULL)) {
        void *pixbuf = api.gdk_pixbuf_loader_get_pixbuf(loader);
        if (pixbuf) {
            api.gtk_window_set_default_icon(pixbuf);
            api.gtk_window_set_icon(state.window, pixbuf);
        }
    } else {
        api.gdk_pixbuf_loader_close(loader, NULL);
    }
    api.g_object_unref(loader);
}

int metabox_gui_run(const char *title, const char *url, const void *icon, unsigned long icon_size,
                    metabox_geometry *geometry) {
    if (!api.gtk_init_check(NULL, NULL)) {
        return -1;
    }
    api.g_set_prgname("metabox");
    memset(&state, 0, sizeof(state));
    state.geometry = *geometry;
    state.previous = *geometry;
    state.wayland = is_wayland();
    void *manager = api.webkit_user_content_manager_new();
    api.webkit_user_content_manager_register_script_message_handler(manager, "metabox");
    connect(manager, "script-message-received::metabox", (void *)on_message);
    void *user_script = api.webkit_user_script_new(script, 1, 0, NULL, NULL);
    api.webkit_user_content_manager_add_script(manager, user_script);
    api.webkit_user_script_unref(user_script);
    state.window = api.gtk_window_new(GTK_WINDOW_TOPLEVEL);
    state.view = api.webkit_web_view_new_with_user_content_manager(manager);
    api.gtk_window_set_title(state.window, title);
    set_icon(icon, icon_size);
    api.gtk_window_set_decorated(state.window, 0);
    if (state.wayland) {
        // NOTE: An undecorated GTK 3 window still asks a Wayland compositor for a server side
        // title bar. A custom title bar (never shown here) makes it announce its own instead.
        api.gtk_window_set_titlebar(state.window, api.gtk_fixed_new());
    }
    api.gtk_window_set_default_size(state.window, geometry->width, geometry->height);
    if (geometry->x >= 0 && geometry->y >= 0) {
        api.gtk_window_move(state.window, geometry->x, geometry->y);
    }
    if (geometry->maximized) {
        api.gtk_window_maximize(state.window);
    }
    api.gtk_container_add(state.window, state.view);
    connect(state.view, "button-press-event", (void *)on_button_press);
    connect(state.view, "button-release-event", (void *)on_button_release);
    connect(state.view, "motion-notify-event", (void *)on_motion);
    connect(state.window, "configure-event", (void *)on_configure);
    connect(state.window, "window-state-event", (void *)on_window_state);
    connect(state.window, "destroy", (void *)on_destroy);
    api.webkit_web_view_load_uri(state.view, url);
    api.gtk_widget_show_all(state.window);
    api.gtk_main();
    *geometry = state.geometry;
    return 0;
}
