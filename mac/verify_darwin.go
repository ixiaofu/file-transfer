//go:build integration

package main

/*
#import <AppKit/AppKit.h>

int simulateDrop(char *path);
// Send mouse events through NSWindow itself, including the transparent title bar.
static void clickWindow(double x,double y,int align){
    dispatch_sync(dispatch_get_main_queue(),^{
        for(NSWindow *w in NSApp.windows) if([w.title isEqual:@"FileTransfer Test"]){
            NSView *v=w.contentView;
            NSSize size=v.bounds.size;
            CGFloat scale=MIN(1,MIN(size.width/1586,size.height/992));
            CGFloat extra=(size.width-1586*scale)/2;
            NSPoint pt=[v convertPoint:NSMakePoint((1+align)*extra+x*scale,size.height-y*scale) toView:nil];
            for (NSInteger i=0;i<3;i++) {
                NSEventType type=i==0?NSEventTypeMouseMoved:(i==1?NSEventTypeLeftMouseDown:NSEventTypeLeftMouseUp);
                NSEvent *e=[NSEvent mouseEventWithType:type location:pt modifierFlags:0 timestamp:NSProcessInfo.processInfo.systemUptime windowNumber:w.windowNumber context:nil eventNumber:1 clickCount:i==0?0:1 pressure:i==1?1:0];
                [w sendEvent:e];
            }
            break;
        }
    });
}
static int testUI(int step) {
    __block int result=-1;
    dispatch_sync(dispatch_get_main_queue(),^{
        NSWindow *target=nil;
        for(NSWindow *w in NSApp.windows) if([w.title isEqual:@"FileTransfer Test"]){target=w;break;}
        if (!target || ![(id)NSApp.delegate respondsToSelector:@selector(statusItem)]) return;
        NSStatusItem *item=[(id)NSApp.delegate valueForKey:@"statusItem"];
        result=0;
        switch(step) {
        case 0:
            if(target.isVisible)result|=1;
            for(NSUInteger t=0;t<3;t++) {
                NSButton *b=[target standardWindowButton:t];
                if(b && !b.hidden && !b.isHiddenOrHasHiddenAncestor) result|=2<<t;
            }
            if(item.button && item.menu.numberOfItems>=8 && [item.menu itemAtIndex:0].view!=nil)result|=16;
            if([target.delegate respondsToSelector:@selector(performDragOperation:)])result|=32;
            break;
        case 1:
            [[target standardWindowButton:NSWindowCloseButton] performClick:nil];break;
        case 2:result=target.isVisible;break;
        case 3:
            [item.menu performActionForItemAtIndex:[item.menu indexOfItemWithTitle:@"显示主窗口"]];break;
        case 4: [NSApp terminate:nil];break;
        case 5:result=target.attachedSheet!=nil; break;
        case 6: if([target.attachedSheet isKindOfClass:NSOpenPanel.class])[(NSOpenPanel *)target.attachedSheet cancel:nil];break;
        case 9: result=target.isKeyWindow && !target.attachedSheet && [target standardWindowButton:NSWindowCloseButton].enabled; break;
        case 8: {
            NSView *v=target.contentView;
            NSButton *b=[target standardWindowButton:NSWindowCloseButton];
            NSRect r=[v convertRect:b.bounds fromView:b];
            result=(int)(v.bounds.size.height-NSMidY(r));
            break;
        }
        case 7:
            [item.menu performActionForItemAtIndex:[item.menu indexOfItemWithTitle:@"设置…"]];break;
        }
    });
    return result;
}
*/
import "C"

func testUI(step int) int { return int(C.testUI(C.int(step))) }

func testDrop(path string) (success bool) {
	withString(path, func(p *C.char) { success = C.simulateDrop(p) != 0 })
	return
}

func clickWindow(x, y, alignment int) { C.clickWindow(C.double(x), C.double(y), C.int(alignment)) }
