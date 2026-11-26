#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <objbase.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wchar.h>

#include "gui.h"

#define WEBVIEW2_CLIENT L"{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
#define WINDOW_CLASS L"metabox"
#define ICON_RESOURCE 1
#define PATH_SIZE 1024

#define ENVIRONMENT_CREATE_CONTROLLER 3
#define CONTROLLER_PUT_IS_VISIBLE 4
#define CONTROLLER_PUT_BOUNDS 6
#define CONTROLLER_MOVE_FOCUS 12
#define CONTROLLER_CLOSE 24
#define CONTROLLER_GET_WEBVIEW 25
#define WEBVIEW_NAVIGATE 5

typedef struct handler handler;

typedef struct {
    HRESULT(STDMETHODCALLTYPE *query_interface)(handler *, REFIID, void **);
    ULONG(STDMETHODCALLTYPE *add_ref)(handler *);
    ULONG(STDMETHODCALLTYPE *release)(handler *);
    HRESULT(STDMETHODCALLTYPE *invoke)(handler *, HRESULT, void *);
} handler_vtbl;

struct handler {
    const handler_vtbl *vtbl;
};

typedef struct {
    void **vtbl;
} com_object;

typedef HRESULT(STDMETHODCALLTYPE *loader_func)(PCWSTR, PCWSTR, void *, handler *);
typedef HRESULT(STDMETHODCALLTYPE *internal_func)(BOOL, int, PCWSTR, void *, handler *);
typedef HRESULT(STDMETHODCALLTYPE *create_controller_func)(com_object *, HWND, handler *);
typedef HRESULT(STDMETHODCALLTYPE *put_visible_func)(com_object *, BOOL);
typedef HRESULT(STDMETHODCALLTYPE *put_bounds_func)(com_object *, RECT);
typedef HRESULT(STDMETHODCALLTYPE *move_focus_func)(com_object *, int);
typedef HRESULT(STDMETHODCALLTYPE *close_func)(com_object *);
typedef HRESULT(STDMETHODCALLTYPE *get_webview_func)(com_object *, com_object **);
typedef HRESULT(STDMETHODCALLTYPE *navigate_func)(com_object *, PCWSTR);
typedef ULONG(STDMETHODCALLTYPE *release_func)(com_object *);

static struct {
    loader_func loader;
    internal_func internal;
} api;

static struct {
    HWND window;
    com_object *controller;
    metabox_geometry *geometry;
    wchar_t *url;
    HRESULT result;
    char error[256];
} state;

static HRESULT STDMETHODCALLTYPE handler_query_interface(handler *self, REFIID id, void **result) {
    (void)id;
    *result = self;
    return S_OK;
}

static ULONG STDMETHODCALLTYPE handler_add_ref(handler *self) {
    (void)self;
    return 1;
}

static ULONG STDMETHODCALLTYPE handler_release(handler *self) {
    (void)self;
    return 1;
}

static void fail(const char *message, HRESULT result) {
    if (state.result == S_OK) {
        state.result = FAILED(result) ? result : E_FAIL;
        snprintf(state.error, sizeof(state.error), "%s (HRESULT 0x%08lx)", message,
                 (unsigned long)state.result);
    }
    if (state.window) {
        DestroyWindow(state.window);
    }
}

static void resize(void) {
    if (!state.controller) {
        return;
    }
    RECT bounds;
    GetClientRect(state.window, &bounds);
    ((put_bounds_func)state.controller->vtbl[CONTROLLER_PUT_BOUNDS])(state.controller, bounds);
}

static HRESULT STDMETHODCALLTYPE on_controller(handler *self, HRESULT result, void *created) {
    (void)self;
    if (FAILED(result) || !created) {
        fail("failed to create WebView2 controller", result);
        return S_OK;
    }
    if (!state.window) {
        ((close_func)((com_object *)created)->vtbl[CONTROLLER_CLOSE])(created);
        return S_OK;
    }
    state.controller = created;
    ((ULONG(STDMETHODCALLTYPE *)(com_object *))state.controller->vtbl[1])(state.controller);
    com_object *webview = NULL;
    if (FAILED(result = ((get_webview_func)state.controller->vtbl[CONTROLLER_GET_WEBVIEW])(
                   state.controller, &webview)) ||
        !webview) {
        fail("failed to get WebView2 view", result);
        return S_OK;
    }
    resize();
    ((put_visible_func)state.controller->vtbl[CONTROLLER_PUT_IS_VISIBLE])(state.controller, TRUE);
    result = ((navigate_func)webview->vtbl[WEBVIEW_NAVIGATE])(webview, state.url);
    ((release_func)webview->vtbl[2])(webview);
    if (FAILED(result)) {
        fail("failed to navigate WebView2", result);
        return S_OK;
    }
    ((move_focus_func)state.controller->vtbl[CONTROLLER_MOVE_FOCUS])(state.controller, 0);
    return S_OK;
}

static const handler_vtbl controller_vtbl = {handler_query_interface, handler_add_ref,
                                             handler_release, on_controller};
static handler controller_handler = {&controller_vtbl};

static HRESULT STDMETHODCALLTYPE on_environment(handler *self, HRESULT result, void *created) {
    (void)self;
    com_object *environment = created;
    if (FAILED(result) || !environment) {
        fail("failed to create WebView2 environment", result);
        return S_OK;
    }
    if (!state.window) {
        return S_OK;
    }
    if (FAILED(result = ((create_controller_func)environment->vtbl[ENVIRONMENT_CREATE_CONTROLLER])(
                   environment, state.window, &controller_handler))) {
        fail("failed to start WebView2 controller", result);
    }
    return S_OK;
}

static const handler_vtbl environment_vtbl = {handler_query_interface, handler_add_ref,
                                              handler_release, on_environment};
static handler environment_handler = {&environment_vtbl};

static int read_registry(HKEY root, const wchar_t *key, const wchar_t *name, wchar_t *value) {
    DWORD size = PATH_SIZE * sizeof(wchar_t);
    if (RegGetValueW(root, key, name, RRF_RT_REG_SZ | RRF_SUBKEY_WOW6464KEY, NULL, value, &size) !=
        ERROR_SUCCESS) {
        return 0;
    }
    return value[0] != 0;
}

static HMODULE load_runtime(void) {
    static const struct {
        HKEY root;
        const wchar_t *key;
    } keys[] = {
        {HKEY_LOCAL_MACHINE,
         L"SOFTWARE\\WOW6432Node\\Microsoft\\EdgeUpdate\\Clients\\" WEBVIEW2_CLIENT},
        {HKEY_CURRENT_USER, L"Software\\Microsoft\\EdgeUpdate\\Clients\\" WEBVIEW2_CLIENT},
        {HKEY_LOCAL_MACHINE, L"SOFTWARE\\Microsoft\\EdgeUpdate\\Clients\\" WEBVIEW2_CLIENT},
    };
    wchar_t location[PATH_SIZE], version[PATH_SIZE], path[PATH_SIZE];
    for (size_t index = 0; index < sizeof(keys) / sizeof(keys[0]); index++) {
        if (!read_registry(keys[index].root, keys[index].key, L"pv", version) ||
            wcscmp(version, L"0.0.0.0") == 0) {
            continue;
        }
        if (!read_registry(keys[index].root, keys[index].key, L"location", location)) {
            DWORD length = ExpandEnvironmentStringsW(
                L"%ProgramFiles(x86)%\\Microsoft\\EdgeWebView\\Application", location, PATH_SIZE);
            if (length == 0 || length > PATH_SIZE) {
                continue;
            }
        }
        _snwprintf(path, PATH_SIZE, L"%ls\\%ls\\EBWebView\\x64\\EmbeddedBrowserWebView.dll",
                   location, version);
        path[PATH_SIZE - 1] = 0;
        HMODULE module = LoadLibraryW(path);
        if (module) {
            return module;
        }
    }
    return NULL;
}

const char *metabox_gui_open(void) {
    HMODULE module = LoadLibraryW(L"WebView2Loader.dll");
    if (module) {
        api.loader =
            (loader_func)(void *)GetProcAddress(module, "CreateCoreWebView2EnvironmentWithOptions");
        if (api.loader) {
            return NULL;
        }
    }
    if (!(module = load_runtime())) {
        return "WebView2 runtime is not installed";
    }
    api.internal = (internal_func)(void *)GetProcAddress(
        module, "CreateWebViewEnvironmentWithOptionsInternal");
    if (!api.internal) {
        return "missing symbol CreateWebViewEnvironmentWithOptionsInternal";
    }
    return NULL;
}

const char *metabox_gui_error(void) {
    return state.error;
}

static wchar_t *widen(const char *text) {
    int length = MultiByteToWideChar(CP_UTF8, 0, text, -1, NULL, 0);
    if (length <= 0) {
        return NULL;
    }
    wchar_t *result = malloc((size_t)length * sizeof(wchar_t));
    if (result) {
        MultiByteToWideChar(CP_UTF8, 0, text, -1, result, length);
    }
    return result;
}

static void save_geometry(metabox_geometry *geometry) {
    if (!geometry) {
        return;
    }
    WINDOWPLACEMENT placement = {.length = sizeof(placement)};
    if (!GetWindowPlacement(state.window, &placement)) {
        return;
    }
    RECT normal = placement.rcNormalPosition;
    geometry->x = normal.left;
    geometry->y = normal.top;
    geometry->width = normal.right - normal.left;
    geometry->height = normal.bottom - normal.top;
    geometry->maximized = placement.showCmd == SW_SHOWMAXIMIZED;
}

static LRESULT CALLBACK window_proc(HWND window, UINT message, WPARAM wparam, LPARAM lparam) {
    switch (message) {
        case WM_SIZE:
            resize();
            return 0;
        case WM_SETFOCUS:
            if (state.controller) {
                ((move_focus_func)state.controller->vtbl[CONTROLLER_MOVE_FOCUS])(state.controller,
                                                                                 0);
            }
            return 0;
        case WM_CLOSE:
            save_geometry(state.geometry);
            DestroyWindow(window);
            return 0;
        case WM_DESTROY:
            if (state.controller) {
                ((close_func)state.controller->vtbl[CONTROLLER_CLOSE])(state.controller);
                ((release_func)state.controller->vtbl[2])(state.controller);
                state.controller = NULL;
            }
            state.window = NULL;
            PostQuitMessage(0);
            return 0;
    }
    return DefWindowProcW(window, message, wparam, lparam);
}

static wchar_t *data_folder(void) {
    wchar_t base[PATH_SIZE];
    DWORD length = GetEnvironmentVariableW(L"LOCALAPPDATA", base, PATH_SIZE);
    if (length == 0 || length >= PATH_SIZE) {
        return NULL;
    }
    wchar_t *result = malloc(PATH_SIZE * sizeof(wchar_t));
    if (result) {
        _snwprintf(result, PATH_SIZE, L"%ls\\metabox\\webview2", base);
        result[PATH_SIZE - 1] = 0;
    }
    return result;
}

static HRESULT create_environment(const wchar_t *folder) {
    if (api.loader) {
        return api.loader(NULL, folder, NULL, &environment_handler);
    }
    return api.internal(TRUE, 0, folder, NULL, &environment_handler);
}

int metabox_gui_run(const char *title, const char *url, const void *icon, unsigned long icon_size,
                    metabox_geometry *geometry) {
    (void)icon;
    (void)icon_size;
    memset(&state, 0, sizeof(state));
    state.geometry = geometry;
    HRESULT initialized = CoInitializeEx(NULL, COINIT_APARTMENTTHREADED);
    HINSTANCE instance = GetModuleHandleW(NULL);
    WNDCLASSEXW window_class = {.cbSize = sizeof(window_class),
                                .lpfnWndProc = window_proc,
                                .hInstance = instance,
                                .hIcon = LoadIconW(instance, MAKEINTRESOURCEW(ICON_RESOURCE)),
                                .hIconSm = LoadIconW(instance, MAKEINTRESOURCEW(ICON_RESOURCE)),
                                .hCursor = LoadCursorW(NULL, (LPCWSTR)IDC_ARROW),
                                .hbrBackground = (HBRUSH)(COLOR_WINDOW + 1),
                                .lpszClassName = WINDOW_CLASS};
    RegisterClassExW(&window_class);
    wchar_t *wide_title = widen(title);
    wchar_t *folder = data_folder();
    state.url = widen(url);
    int x = geometry->x >= 0 ? geometry->x : CW_USEDEFAULT;
    int y = geometry->y >= 0 ? geometry->y : CW_USEDEFAULT;
    state.window =
        CreateWindowExW(0, WINDOW_CLASS, wide_title ? wide_title : L"metabox", WS_OVERLAPPEDWINDOW,
                        x, y, geometry->width, geometry->height, NULL, NULL, instance, NULL);
    int result = 0;
    if (!state.window || !state.url) {
        snprintf(state.error, sizeof(state.error), "failed to create window (error %lu)",
                 (unsigned long)GetLastError());
        result = -1;
    } else {
        ShowWindow(state.window, geometry->maximized ? SW_SHOWMAXIMIZED : SW_SHOWNORMAL);
        UpdateWindow(state.window);
        HRESULT created = create_environment(folder);
        if (FAILED(created)) {
            fail("failed to start WebView2 environment", created);
        }
        MSG message;
        while (GetMessageW(&message, NULL, 0, 0) > 0) {
            TranslateMessage(&message);
            DispatchMessageW(&message);
        }
        if (state.result != S_OK) {
            result = -1;
        }
    }
    free(wide_title);
    free(folder);
    free(state.url);
    state.url = NULL;
    state.geometry = NULL;
    if (SUCCEEDED(initialized)) {
        CoUninitialize();
    }
    return result;
}
