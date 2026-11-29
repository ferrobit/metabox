#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <objbase.h>
#include <stddef.h>
#include <shellapi.h>
#include <shlobj.h>
#include <winioctl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wchar.h>

#include "gui.h"

#define WEBVIEW2_CLIENT L"{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
#define WINDOW_CLASS L"metabox"
#define DIALOG_CLASS L"metabox-dialog"
#define DIALOG_PAGE L"dialog.html"
#define DIALOG_LIMIT 16
#define DIALOG_WIDTH 640
#define DIALOG_HEIGHT 480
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
#define WEBVIEW_ADD_NEW_WINDOW_REQUESTED 44
#define WEBVIEW_ADD_DOCUMENT_TITLE_CHANGED 46
#define WEBVIEW_GET_DOCUMENT_TITLE 48
#define WEBVIEW_ADD_WINDOW_CLOSE_REQUESTED 59
#define REQUEST_GET_URI 3
#define REQUEST_PUT_NEW_WINDOW 4
#define REQUEST_PUT_HANDLED 6
#define REQUEST_GET_DEFERRAL 9
#define REQUEST_GET_WINDOW_FEATURES 10
#define FEATURES_HAS_POSITION 3
#define FEATURES_HAS_SIZE 4
#define FEATURES_LEFT 5
#define FEATURES_TOP 6
#define FEATURES_HEIGHT 7
#define FEATURES_WIDTH 8
#define DEFERRAL_COMPLETE 3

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

typedef struct event_handler event_handler;

typedef struct {
    HRESULT(STDMETHODCALLTYPE *query_interface)(event_handler *, REFIID, void **);
    ULONG(STDMETHODCALLTYPE *add_ref)(event_handler *);
    ULONG(STDMETHODCALLTYPE *release)(event_handler *);
    HRESULT(STDMETHODCALLTYPE *invoke)(event_handler *, com_object *, com_object *);
} event_vtbl;

struct event_handler {
    const event_vtbl *vtbl;
};

typedef struct {
    INT64 value;
} event_token;

/* NOTE: A dialog of the page opened with window.open("dialog.html") gets a window of its own. */
typedef struct {
    handler created;
    event_handler closed;
    event_handler titled;
    HWND window;
    HWND owner;
    com_object *controller;
    com_object *webview;
    com_object *request;
    com_object *deferral;
    int pending;
} dialog_window;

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
typedef ULONG(STDMETHODCALLTYPE *add_ref_func)(com_object *);
typedef HRESULT(STDMETHODCALLTYPE *add_event_func)(com_object *, event_handler *, event_token *);
typedef HRESULT(STDMETHODCALLTYPE *get_text_func)(com_object *, LPWSTR *);
typedef HRESULT(STDMETHODCALLTYPE *get_object_func)(com_object *, com_object **);
typedef HRESULT(STDMETHODCALLTYPE *put_object_func)(com_object *, com_object *);
typedef HRESULT(STDMETHODCALLTYPE *put_flag_func)(com_object *, BOOL);
typedef HRESULT(STDMETHODCALLTYPE *get_flag_func)(com_object *, BOOL *);
typedef HRESULT(STDMETHODCALLTYPE *get_number_func)(com_object *, UINT32 *);
typedef HRESULT(STDMETHODCALLTYPE *complete_func)(com_object *);
typedef UINT(WINAPI *dpi_func)(HWND);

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
    com_object *environment;
    dialog_window *dialogs[DIALOG_LIMIT];
    int dialog_count;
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

static HRESULT STDMETHODCALLTYPE event_query_interface(event_handler *self, REFIID id,
                                                       void **result) {
    (void)id;
    *result = self;
    return S_OK;
}

static ULONG STDMETHODCALLTYPE event_add_ref(event_handler *self) {
    (void)self;
    return 1;
}

static ULONG STDMETHODCALLTYPE event_release(event_handler *self) {
    (void)self;
    return 1;
}

static void release(com_object *object) {
    if (object) {
        ((release_func)object->vtbl[2])(object);
    }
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

static dialog_window *dialog_from(void *member, size_t offset) {
    return (dialog_window *)((char *)member - offset);
}

static HWND top_window(void) {
    for (int index = state.dialog_count - 1; index >= 0; index--) {
        if (state.dialogs[index]->window) {
            return state.dialogs[index]->window;
        }
    }
    return state.window;
}

static void finish_request(dialog_window *dialog, com_object *webview) {
    if (dialog->request) {
        if (webview) {
            ((put_object_func)dialog->request->vtbl[REQUEST_PUT_NEW_WINDOW])(dialog->request,
                                                                             webview);
            ((put_flag_func)dialog->request->vtbl[REQUEST_PUT_HANDLED])(dialog->request, TRUE);
        }
        release(dialog->request);
        dialog->request = NULL;
    }
    if (dialog->deferral) {
        ((complete_func)dialog->deferral->vtbl[DEFERRAL_COMPLETE])(dialog->deferral);
        release(dialog->deferral);
        dialog->deferral = NULL;
    }
}

static void forget_dialog(dialog_window *dialog) {
    for (int index = 0; index < state.dialog_count; index++) {
        if (state.dialogs[index] == dialog) {
            for (int next = index; next + 1 < state.dialog_count; next++) {
                state.dialogs[next] = state.dialogs[next + 1];
            }
            state.dialog_count--;
            break;
        }
    }
}

static void resize_dialog(dialog_window *dialog) {
    if (!dialog->controller) {
        return;
    }
    RECT bounds;
    GetClientRect(dialog->window, &bounds);
    ((put_bounds_func)dialog->controller->vtbl[CONTROLLER_PUT_BOUNDS])(dialog->controller, bounds);
}

static HRESULT STDMETHODCALLTYPE on_dialog_close(event_handler *self, com_object *sender,
                                                 com_object *args) {
    (void)sender;
    (void)args;
    dialog_window *dialog = dialog_from(self, offsetof(dialog_window, closed));
    if (dialog->window) {
        PostMessageW(dialog->window, WM_CLOSE, 0, 0);
    }
    return S_OK;
}

static HRESULT STDMETHODCALLTYPE on_dialog_title(event_handler *self, com_object *sender,
                                                 com_object *args) {
    (void)args;
    dialog_window *dialog = dialog_from(self, offsetof(dialog_window, titled));
    LPWSTR title = NULL;
    if (dialog->window &&
        SUCCEEDED(((get_text_func)sender->vtbl[WEBVIEW_GET_DOCUMENT_TITLE])(sender, &title)) &&
        title) {
        SetWindowTextW(dialog->window, title);
    }
    CoTaskMemFree(title);
    return S_OK;
}

static HRESULT STDMETHODCALLTYPE on_dialog_controller(handler *self, HRESULT result,
                                                      void *created) {
    dialog_window *dialog = dialog_from(self, offsetof(dialog_window, created));
    dialog->pending = 0;
    if (FAILED(result) || !created || !dialog->window) {
        finish_request(dialog, NULL);
        if (created) {
            ((close_func)((com_object *)created)->vtbl[CONTROLLER_CLOSE])(created);
        }
        if (dialog->window) {
            DestroyWindow(dialog->window);
        } else {
            free(dialog);
        }
        return S_OK;
    }
    dialog->controller = created;
    ((add_ref_func)dialog->controller->vtbl[1])(dialog->controller);
    if (FAILED(((get_webview_func)dialog->controller->vtbl[CONTROLLER_GET_WEBVIEW])(
            dialog->controller, &dialog->webview)) ||
        !dialog->webview) {
        finish_request(dialog, NULL);
        DestroyWindow(dialog->window);
        return S_OK;
    }
    event_token token;
    ((add_event_func)dialog->webview->vtbl[WEBVIEW_ADD_WINDOW_CLOSE_REQUESTED])(
        dialog->webview, &dialog->closed, &token);
    ((add_event_func)dialog->webview->vtbl[WEBVIEW_ADD_DOCUMENT_TITLE_CHANGED])(
        dialog->webview, &dialog->titled, &token);
    resize_dialog(dialog);
    ((put_visible_func)dialog->controller->vtbl[CONTROLLER_PUT_IS_VISIBLE])(dialog->controller,
                                                                            TRUE);
    finish_request(dialog, dialog->webview);
    ((move_focus_func)dialog->controller->vtbl[CONTROLLER_MOVE_FOCUS])(dialog->controller, 0);
    return S_OK;
}

static const handler_vtbl dialog_controller_vtbl = {handler_query_interface, handler_add_ref,
                                                    handler_release, on_dialog_controller};
static const event_vtbl dialog_close_vtbl = {event_query_interface, event_add_ref, event_release,
                                             on_dialog_close};
static const event_vtbl dialog_title_vtbl = {event_query_interface, event_add_ref, event_release,
                                             on_dialog_title};

static UINT window_dpi(HWND window) {
    static dpi_func get_dpi = NULL;
    static int loaded = 0;
    if (!loaded) {
        loaded = 1;
        get_dpi = (dpi_func)(void *)GetProcAddress(GetModuleHandleW(L"user32.dll"),
                                                   "GetDpiForWindow");
    }
    UINT result = get_dpi ? get_dpi(window) : 0;
    return result ? result : 96;
}

static UINT32 feature(com_object *features, int index) {
    UINT32 result = 0;
    ((get_number_func)features->vtbl[index])(features, &result);
    return result;
}

/* NOTE: The page gives the size of the client area and the place of the window in CSS pixels. */
static RECT dialog_rect(com_object *request, HWND owner, DWORD style) {
    RECT bounds;
    GetWindowRect(owner, &bounds);
    UINT dpi = window_dpi(owner);
    int width = MulDiv(DIALOG_WIDTH, dpi, 96);
    int height = MulDiv(DIALOG_HEIGHT, dpi, 96);
    int left = -1;
    int top = -1;
    com_object *features = NULL;
    if (SUCCEEDED(((get_object_func)request->vtbl[REQUEST_GET_WINDOW_FEATURES])(request,
                                                                                &features)) &&
        features) {
        BOOL flag = FALSE;
        if (SUCCEEDED(((get_flag_func)features->vtbl[FEATURES_HAS_SIZE])(features, &flag)) &&
            flag) {
            width = MulDiv((int)feature(features, FEATURES_WIDTH), dpi, 96);
            height = MulDiv((int)feature(features, FEATURES_HEIGHT), dpi, 96);
        }
        flag = FALSE;
        if (SUCCEEDED(((get_flag_func)features->vtbl[FEATURES_HAS_POSITION])(features, &flag)) &&
            flag) {
            left = MulDiv((int)feature(features, FEATURES_LEFT), dpi, 96);
            top = MulDiv((int)feature(features, FEATURES_TOP), dpi, 96);
        }
        release(features);
    }
    RECT result = {0, 0, width, height};
    AdjustWindowRectEx(&result, style, FALSE, 0);
    width = result.right - result.left;
    height = result.bottom - result.top;
    if (left < 0 || top < 0) {
        left = bounds.left + (bounds.right - bounds.left - width) / 2;
        top = bounds.top + (bounds.bottom - bounds.top - height) / 2;
    }
    result.left = left;
    result.top = top;
    result.right = left + width;
    result.bottom = top + height;
    return result;
}

static int dialog_page(const wchar_t *uri) {
    size_t length = state.url ? wcslen(state.url) : 0;
    return length && wcsncmp(uri, state.url, length) == 0 &&
           wcsncmp(uri + length, DIALOG_PAGE, wcslen(DIALOG_PAGE)) == 0;
}

static HRESULT STDMETHODCALLTYPE on_new_window(event_handler *self, com_object *sender,
                                               com_object *request) {
    (void)self;
    (void)sender;
    LPWSTR uri = NULL;
    if (FAILED(((get_text_func)request->vtbl[REQUEST_GET_URI])(request, &uri)) || !uri) {
        return S_OK;
    }
    int page = dialog_page(uri);
    if (!page) {
        if (wcsncmp(uri, L"http://", 7) == 0 || wcsncmp(uri, L"https://", 8) == 0) {
            ShellExecuteW(NULL, L"open", uri, NULL, NULL, SW_SHOWNORMAL);
        }
        ((put_flag_func)request->vtbl[REQUEST_PUT_HANDLED])(request, TRUE);
    }
    CoTaskMemFree(uri);
    if (!page || !state.environment || state.dialog_count >= DIALOG_LIMIT) {
        return S_OK;
    }
    dialog_window *dialog = calloc(1, sizeof(*dialog));
    if (!dialog) {
        return S_OK;
    }
    dialog->created.vtbl = &dialog_controller_vtbl;
    dialog->closed.vtbl = &dialog_close_vtbl;
    dialog->titled.vtbl = &dialog_title_vtbl;
    dialog->owner = top_window();
    DWORD style = WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_THICKFRAME;
    RECT rect = dialog_rect(request, dialog->owner, style);
    dialog->window = CreateWindowExW(WS_EX_DLGMODALFRAME, DIALOG_CLASS, L"", style, rect.left,
                                     rect.top, rect.right - rect.left, rect.bottom - rect.top,
                                     dialog->owner, NULL, GetModuleHandleW(NULL), dialog);
    if (!dialog->window) {
        free(dialog);
        return S_OK;
    }
    dialog->request = request;
    ((add_ref_func)request->vtbl[1])(request);
    ((get_object_func)request->vtbl[REQUEST_GET_DEFERRAL])(request, &dialog->deferral);
    state.dialogs[state.dialog_count++] = dialog;
    EnableWindow(dialog->owner, FALSE);
    ShowWindow(dialog->window, SW_SHOWNORMAL);
    dialog->pending = 1;
    create_controller_func create =
        (create_controller_func)state.environment->vtbl[ENVIRONMENT_CREATE_CONTROLLER];
    HRESULT result = create(state.environment, dialog->window, &dialog->created);
    if (FAILED(result)) {
        dialog->pending = 0;
        finish_request(dialog, NULL);
        DestroyWindow(dialog->window);
    }
    return S_OK;
}

static const event_vtbl new_window_vtbl = {event_query_interface, event_add_ref, event_release,
                                           on_new_window};
static event_handler new_window_handler = {&new_window_vtbl};

static LRESULT CALLBACK dialog_proc(HWND window, UINT message, WPARAM wparam, LPARAM lparam) {
    if (message == WM_NCCREATE) {
        CREATESTRUCTW *create = (CREATESTRUCTW *)lparam;
        SetWindowLongPtrW(window, GWLP_USERDATA, (LONG_PTR)create->lpCreateParams);
    }
    dialog_window *dialog = (dialog_window *)GetWindowLongPtrW(window, GWLP_USERDATA);
    if (!dialog) {
        return DefWindowProcW(window, message, wparam, lparam);
    }
    switch (message) {
        case WM_SIZE:
            resize_dialog(dialog);
            return 0;
        case WM_SETFOCUS:
            if (dialog->controller) {
                ((move_focus_func)dialog->controller->vtbl[CONTROLLER_MOVE_FOCUS])(
                    dialog->controller, 0);
            }
            return 0;
        case WM_CLOSE:
            /* NOTE: The owner is enabled first, so Windows activates it and not another program. */
            EnableWindow(dialog->owner, TRUE);
            DestroyWindow(window);
            return 0;
        case WM_DESTROY:
            SetWindowLongPtrW(window, GWLP_USERDATA, 0);
            EnableWindow(dialog->owner, TRUE);
            if (GetActiveWindow() == window || GetForegroundWindow() == window) {
                SetForegroundWindow(dialog->owner);
            }
            forget_dialog(dialog);
            finish_request(dialog, NULL);
            if (dialog->controller) {
                ((close_func)dialog->controller->vtbl[CONTROLLER_CLOSE])(dialog->controller);
                release(dialog->controller);
                dialog->controller = NULL;
            }
            release(dialog->webview);
            dialog->webview = NULL;
            dialog->window = NULL;
            if (!dialog->pending) {
                free(dialog);
            }
            return 0;
    }
    return DefWindowProcW(window, message, wparam, lparam);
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
    event_token token;
    ((add_event_func)webview->vtbl[WEBVIEW_ADD_NEW_WINDOW_REQUESTED])(webview, &new_window_handler,
                                                                     &token);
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
    if (!state.environment) {
        state.environment = environment;
        ((add_ref_func)environment->vtbl[1])(environment);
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
    WNDCLASSEXW dialog_class = window_class;
    dialog_class.lpfnWndProc = dialog_proc;
    dialog_class.lpszClassName = DIALOG_CLASS;
    RegisterClassExW(&dialog_class);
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
    release(state.environment);
    state.environment = NULL;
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
