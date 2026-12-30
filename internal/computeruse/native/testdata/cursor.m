// Render the real AppKit views offscreen. Never request AX access.
#import "../device_darwin.m"
#include <assert.h>

static void paint(NSView *view,CGFloat x,CGFloat y) {
    NSBitmapImageRep *image=[view bitmapImageRepForCachingDisplayInRect:view.bounds];
    [view cacheDisplayInRect:view.bounds toBitmapImageRep:image];
    NSShadow *shadow=[[[NSShadow alloc] init] autorelease];
    shadow.shadowColor=[NSColor colorWithSRGBRed:0.1 green:0.08 blue:0.23 alpha:0.25];
    shadow.shadowOffset=NSMakeSize(0,-2); shadow.shadowBlurRadius=4;
    [NSGraphicsContext saveGraphicsState];
    [shadow set];
    [image drawInRect:NSOffsetRect(view.bounds,x,y) fromRect:NSZeroRect operation:NSCompositingOperationSourceOver fraction:1 respectFlipped:NO hints:nil];
    [NSGraphicsContext restoreGraphicsState];
}
int main(void){
    @autoreleasepool {
        [NSApplication sharedApplication];
        createCursor();
        NSRect screen=NSMakeRect(-1440,0,1440,900);
        NSImage *preview=[[NSImage alloc] initWithSize:NSMakeSize(726,210)];
        [preview lockFocus];
        [[NSColor colorWithSRGBRed:0.96 green:0.96 blue:0.99 alpha:1] setFill];
        NSRectFill(NSMakeRect(0,0,726,210));
        NSInteger stages[]={Thinking,Reading,Filling,Opening,Clicking,Paused};
        for(int i=0;i<6;i++){
            phase=stages[i];
            CGFloat width=configureBadge();
            assert(arrow.ignoresMouseEvents && bar.ignoresMouseEvents==(phase!=Paused));
            assert(resumeButton.hidden==(phase!=Paused) && stopButton.hidden==(phase!=Paused));
            assert(NSContainsRect(screen,badgeBounds(NSMakePoint(-1438,895),screen,width)));
            assert(NSContainsRect(screen,badgeBounds(NSMakePoint(-2,2),screen,width)));
            [bar setContentSize:NSMakeSize(width,31)];
            CGFloat x=25+(i%3)*238,y=125-(i/3)*95;
            if(phase!=Paused)paint(arrow.contentView,x,y+30);
            paint(bar.contentView,x+19,y);
        }
        [preview unlockFocus];
        if(getenv("KABIN_CURSOR_PREVIEW")){
            NSBitmapImageRep *rep=[NSBitmapImageRep imageRepWithData:preview.TIFFRepresentation];
            NSData *png=[rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
            assert([png writeToFile:[NSString stringWithUTF8String:getenv("KABIN_CURSOR_PREVIEW")] atomically:YES]);
        }
        [preview release];
        [resumeButton performClick:nil]; assert(atomic_load(&command)==3);
        [stopButton performClick:nil]; assert(atomic_load(&command)==4);
        cuClose(); assert(!bar && !arrow);
    }
    return 0;
}
