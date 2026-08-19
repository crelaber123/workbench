//go:build darwin

#import <Cocoa/Cocoa.h>

void workbenchSetAppIconPNG(const void *data, int len) {
  @autoreleasepool {
    if (data == NULL || len <= 0) {
      return;
    }
    NSData *nsData = [NSData dataWithBytes:data length:(NSUInteger)len];
    NSImage *image = [[NSImage alloc] initWithData:nsData];
    if (image != nil) {
      [NSApp setApplicationIconImage:image];
    }
  }
}
