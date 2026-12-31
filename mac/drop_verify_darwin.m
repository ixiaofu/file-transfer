//go:build integration

#import <AppKit/AppKit.h>
@interface FTTestDrop:NSObject
@property(strong) NSPasteboard *draggingPasteboard;
@end
@implementation FTTestDrop
@end

// Test-only pasteboard is private. The user's clipboard is untouched.
int simulateDrop(char *path){
    __block int result=0;
    dispatch_sync(dispatch_get_main_queue(),^{
        FTTestDrop *drag=[FTTestDrop new];
        drag.draggingPasteboard=[NSPasteboard pasteboardWithUniqueName];
        NSURL *url=[NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
        [drag.draggingPasteboard writeObjects:@[url]];
        id<NSDraggingDestination> dest=(id)NSApp.delegate;
        if([dest draggingEntered:(id)drag]==NSDragOperationCopy &&
           [dest draggingUpdated:(id)drag]==NSDragOperationCopy &&
           [dest prepareForDragOperation:(id)drag] &&
           [dest performDragOperation:(id)drag])result=1;
        [drag.draggingPasteboard releaseGlobally];
    });
    return result;
}
