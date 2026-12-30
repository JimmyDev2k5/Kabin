#import <Cocoa/Cocoa.h>

// Lives only as long as the floating Screen AI web view. All commands and
// window state transitions are serialized on the AppKit main thread.
@interface KabinVisualGuide : NSObject
- (instancetype)initWithPanel:(NSPanel *)panel;
- (void)handle:(NSDictionary *)body reply:(void (^)(id,NSString *))reply;
- (void)stop;
- (void)avoidTarget;
@end
