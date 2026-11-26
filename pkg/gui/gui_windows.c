#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <objbase.h>
#include <shlobj.h>
#include <winioctl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wchar.h>

#include "gui.h"

#define WEBVIEW2_CLIENT L"{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
#define WINDOW_CLASS L"metabox"
#define ICON_RESOURCE 1
#define PATH_SIZE 1024
#define EDGE_LINKS L"%LOCALAPPDATA%\\metabox\\edge"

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

static char diagnostics[2048];
static char runtime[PATH_SIZE * 3];
static wchar_t link_path[PATH_SIZE];

typedef struct {
    DWORD tag;
    WORD data_length;
    WORD reserved;
    WORD substitute_offset;
    WORD substitute_length;
    WORD print_offset;
    WORD print_length;
    wchar_t path[1];
} junction_buffer;

static struct {
    HWND window;
    com_object *controller;
    metabox_geometry *geometry;
    wchar_t *url;
    HRESULT result;
    char error[PATH_SIZE * 3 + 256];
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
        snprintf(state.error, sizeof(state.error), "%s (HRESULT 0x%08lx, runtime '%s')", message,
                 (unsigned long)state.result, runtime[0] ? runtime : "WebView2Loader.dll");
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

static void note(const char *text) {
    size_t length = strlen(diagnostics);
    snprintf(diagnostics + length, sizeof(diagnostics) - length, "%s%s", length ? "; " : "", text);
}

static void note_path(const char *prefix, const wchar_t *path, DWORD error) {
    char utf8[PATH_SIZE * 3], text[PATH_SIZE * 3 + 64];
    if (!WideCharToMultiByte(CP_UTF8, 0, path, -1, utf8, sizeof(utf8), NULL, NULL)) {
        utf8[0] = 0;
    }
    snprintf(text, sizeof(text), "%s '%s' (error %lu)", prefix, utf8, (unsigned long)error);
    note(text);
}

static int read_registry(HKEY root, const wchar_t *key, DWORD view, const wchar_t *name,
                         wchar_t *value) {
    DWORD size = PATH_SIZE * sizeof(wchar_t);
    if (RegGetValueW(root, key, name, RRF_RT_REG_SZ | view, NULL, value, &size) != ERROR_SUCCESS) {
        return 0;
    }
    return value[0] != 0;
}

static HMODULE load_version(const wchar_t *location, const wchar_t *version) {
    wchar_t path[PATH_SIZE];
    _snwprintf(path, PATH_SIZE, L"%ls\\%ls\\EBWebView\\x64\\EmbeddedBrowserWebView.dll", location,
               version);
    path[PATH_SIZE - 1] = 0;
    if (GetFileAttributesW(path) == INVALID_FILE_ATTRIBUTES) {
        note_path("missing", path, GetLastError());
        return NULL;
    }
    // NOTE: The altered search path lets the DLL find its neighbours in the runtime folder.
    HMODULE module = LoadLibraryExW(path, NULL, LOAD_WITH_ALTERED_SEARCH_PATH);
    if (!module) {
        note_path("failed to load", path, GetLastError());
    } else if (!WideCharToMultiByte(CP_UTF8, 0, path, -1, runtime, sizeof(runtime), NULL, NULL)) {
        runtime[0] = 0;
    }
    return module;
}

static int newer_version(const wchar_t *candidate, const wchar_t *current) {
    unsigned candidate_parts[4] = {0}, current_parts[4] = {0};
    if (swscanf(candidate, L"%u.%u.%u.%u", &candidate_parts[0], &candidate_parts[1],
                &candidate_parts[2], &candidate_parts[3]) != 4) {
        return 0;
    }
    swscanf(current, L"%u.%u.%u.%u", &current_parts[0], &current_parts[1], &current_parts[2],
            &current_parts[3]);
    for (int index = 0; index < 4; index++) {
        if (candidate_parts[index] != current_parts[index]) {
            return candidate_parts[index] > current_parts[index];
        }
    }
    return 0;
}

static int expand(const wchar_t *pattern, wchar_t *result) {
    DWORD length = ExpandEnvironmentStringsW(pattern, result, PATH_SIZE);
    return length != 0 && length <= PATH_SIZE && !wcschr(result, L'%');
}

static int newest_version(const wchar_t *location, wchar_t *version) {
    wchar_t search[PATH_SIZE];
    _snwprintf(search, PATH_SIZE, L"%ls\\*", location);
    search[PATH_SIZE - 1] = 0;
    version[0] = 0;
    WIN32_FIND_DATAW entry;
    HANDLE find = FindFirstFileW(search, &entry);
    if (find == INVALID_HANDLE_VALUE) {
        note_path("no folder", location, GetLastError());
        return 0;
    }
    do {
        if ((entry.dwFileAttributes & FILE_ATTRIBUTE_DIRECTORY) &&
            newer_version(entry.cFileName, version)) {
            wcsncpy(version, entry.cFileName, PATH_SIZE - 1);
            version[PATH_SIZE - 1] = 0;
        }
    } while (FindNextFileW(find, &entry));
    FindClose(find);
    if (!version[0]) {
        note_path("no versions in", location, ERROR_FILE_NOT_FOUND);
        return 0;
    }
    return 1;
}

static HMODULE scan_folder(const wchar_t *pattern) {
    wchar_t location[PATH_SIZE], version[PATH_SIZE];
    if (!expand(pattern, location) || !newest_version(location, version)) {
        return NULL;
    }
    return load_version(location, version);
}

static void remove_link(void) {
    if (link_path[0]) {
        RemoveDirectoryW(link_path);
        link_path[0] = 0;
    }
    wchar_t base[PATH_SIZE];
    if (expand(EDGE_LINKS, base)) {
        RemoveDirectoryW(base);
    }
}

static void remove_stale_links(const wchar_t *base) {
    wchar_t search[PATH_SIZE], path[PATH_SIZE];
    _snwprintf(search, PATH_SIZE, L"%ls\\*", base);
    search[PATH_SIZE - 1] = 0;
    WIN32_FIND_DATAW entry;
    HANDLE find = FindFirstFileW(search, &entry);
    if (find == INVALID_HANDLE_VALUE) {
        return;
    }
    do {
        if (entry.dwFileAttributes & FILE_ATTRIBUTE_REPARSE_POINT) {
            _snwprintf(path, PATH_SIZE, L"%ls\\%ls", base, entry.cFileName);
            path[PATH_SIZE - 1] = 0;
            RemoveDirectoryW(path);
        }
    } while (FindNextFileW(find, &entry));
    FindClose(find);
}

static int create_junction(const wchar_t *link, const wchar_t *target) {
    size_t target_length = wcslen(target);
    size_t substitute_size = (target_length + 4) * sizeof(wchar_t);
    size_t print_size = target_length * sizeof(wchar_t);
    size_t data_size = 8 + substitute_size + sizeof(wchar_t) + print_size + sizeof(wchar_t);
    junction_buffer *buffer = calloc(1, 8 + data_size);
    if (!buffer) {
        return 0;
    }
    buffer->tag = IO_REPARSE_TAG_MOUNT_POINT;
    buffer->data_length = (WORD)data_size;
    buffer->substitute_length = (WORD)substitute_size;
    buffer->print_offset = (WORD)(substitute_size + sizeof(wchar_t));
    buffer->print_length = (WORD)print_size;
    memcpy(buffer->path, L"\\??\\", 4 * sizeof(wchar_t));
    memcpy(buffer->path + 4, target, print_size);
    memcpy(buffer->path + target_length + 5, target, print_size);
    int result = 0;
    if (CreateDirectoryW(link, NULL)) {
        HANDLE handle =
            CreateFileW(link, GENERIC_WRITE, 0, NULL, OPEN_EXISTING,
                        FILE_FLAG_BACKUP_SEMANTICS | FILE_FLAG_OPEN_REPARSE_POINT, NULL);
        DWORD returned = 0;
        if (handle != INVALID_HANDLE_VALUE) {
            result = DeviceIoControl(handle, FSCTL_SET_REPARSE_POINT, buffer,
                                     (DWORD)(8 + data_size), NULL, 0, &returned, NULL);
            CloseHandle(handle);
        }
        if (!result) {
            note_path("failed to link", link, GetLastError());
            RemoveDirectoryW(link);
        }
    } else {
        note_path("failed to create", link, GetLastError());
    }
    free(buffer);
    return result;
}

static HMODULE load_edge(void) {
    static const wchar_t *folders[] = {
        L"%ProgramFiles(x86)%\\Microsoft\\Edge\\Application",
        L"%ProgramFiles%\\Microsoft\\Edge\\Application",
    };
    wchar_t base[PATH_SIZE], location[PATH_SIZE], version[PATH_SIZE], target[PATH_SIZE];
    if (!expand(EDGE_LINKS, base)) {
        return NULL;
    }
    for (size_t index = 0; index < sizeof(folders) / sizeof(folders[0]); index++) {
        if (!expand(folders[index], location) || !newest_version(location, version)) {
            continue;
        }
        _snwprintf(target, PATH_SIZE, L"%ls\\%ls", location, version);
        target[PATH_SIZE - 1] = 0;
        _snwprintf(link_path, PATH_SIZE, L"%ls\\%ls", base, version);
        link_path[PATH_SIZE - 1] = 0;
        // NOTE: WebView2 refuses runtime paths with \Edge\Application\, so a junction hides it.
        SHCreateDirectoryExW(NULL, base, NULL);
        if (create_junction(link_path, target)) {
            HMODULE module = load_version(base, version);
            if (module) {
                return module;
            }
        }
        remove_link();
    }
    return NULL;
}

static HMODULE load_runtime(void) {
    static const wchar_t *key = L"SOFTWARE\\Microsoft\\EdgeUpdate\\Clients\\" WEBVIEW2_CLIENT;
    static const struct {
        HKEY root;
        DWORD view;
    } keys[] = {
        {HKEY_LOCAL_MACHINE, RRF_SUBKEY_WOW6432KEY},
        {HKEY_CURRENT_USER, RRF_SUBKEY_WOW6432KEY},
        {HKEY_LOCAL_MACHINE, RRF_SUBKEY_WOW6464KEY},
        {HKEY_CURRENT_USER, RRF_SUBKEY_WOW6464KEY},
    };
    static const wchar_t *folders[] = {
        L"%ProgramFiles(x86)%\\Microsoft\\EdgeWebView\\Application",
        L"%ProgramFiles%\\Microsoft\\EdgeWebView\\Application",
        L"%LOCALAPPDATA%\\Microsoft\\EdgeWebView\\Application",
        L"%ProgramFiles(x86)%\\Microsoft\\Edge Beta\\Application",
        L"%ProgramFiles(x86)%\\Microsoft\\Edge Dev\\Application",
        L"%LOCALAPPDATA%\\Microsoft\\Edge SxS\\Application",
    };
    wchar_t location[PATH_SIZE], version[PATH_SIZE];
    HMODULE module = NULL;
    for (size_t index = 0; index < sizeof(keys) / sizeof(keys[0]) && !module; index++) {
        if (!read_registry(keys[index].root, key, keys[index].view, L"pv", version) ||
            wcscmp(version, L"0.0.0.0") == 0) {
            continue;
        } else if (read_registry(keys[index].root, key, keys[index].view, L"location", location)) {
            module = load_version(location, version);
        }
    }
    if (!module) {
        note("no usable WebView2 registry entry");
    }
    for (size_t index = 0; index < sizeof(folders) / sizeof(folders[0]) && !module; index++) {
        module = scan_folder(folders[index]);
    }
    if (!module) {
        module = load_edge();
    }
    return module;
}

const char *metabox_gui_open(void) {
    diagnostics[0] = 0;
    wchar_t base[PATH_SIZE];
    if (expand(EDGE_LINKS, base)) {
        // NOTE: A killed process leaves its Edge junction behind, so remove it on every start.
        remove_stale_links(base);
        RemoveDirectoryW(base);
    }
    HMODULE module = LoadLibraryW(L"WebView2Loader.dll");
    if (module) {
        api.loader =
            (loader_func)(void *)GetProcAddress(module, "CreateCoreWebView2EnvironmentWithOptions");
        if (api.loader) {
            return NULL;
        }
    }
    if (!(module = load_runtime())) {
        static char message[sizeof(diagnostics) + 64];
        snprintf(message, sizeof(message), "WebView2 runtime is not found: %s", diagnostics);
        return message;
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
    remove_link();
    if (SUCCEEDED(initialized)) {
        CoUninitialize();
    }
    return result;
}
