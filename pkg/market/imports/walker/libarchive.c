//go:build !windows

#include <errno.h>
#include "libarchive.h"
#include "_cgo_export.h"

static la_ssize_t walker_read(struct archive *archive, void *data, const void **block) {
	return walkerRead(archive, (walker_source *)data, (void **)block);
}

int walker_open(struct archive *archive, walker_source *source) {
	return archive_read_open(archive, source, NULL, walker_read, NULL);
}

void walker_set_error(struct archive *archive, const char *message) {
	archive_set_error(archive, EIO, "%s", message);
}

int walker_entry_regular(struct archive_entry *entry) {
	return archive_entry_filetype(entry) == AE_IFREG;
}
