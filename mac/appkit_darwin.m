#import <AppKit/AppKit.h>
#import <CoreText/CoreText.h>
#import <Network/Network.h>
#import <IOKit/IOKitLib.h>
#import <dns_sd.h>
#import "bridge.h"
#import "_cgo_export.h"

static __weak NSWindow *window;

static nw_browser_t browser;
static NSUInteger generation;

static int sendEvent(const char *action, NSArray *files) {
    if (!files) return ftEvent((char *)action,NULL);
    NSData *json=[NSJSONSerialization dataWithJSONObject:files options:0 error:nil];
    NSString *s=[[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding];
    return ftEvent((char *)action,(char *)s.UTF8String);
}
static void showWindow(void) {
    [NSApp activateIgnoringOtherApps:YES];
    if (window.miniaturized) [window deminiaturize:nil];
    [window makeKeyAndOrderFront:nil];
}
void ftHide(void){ dispatch_async(dispatch_get_main_queue(),^{[window orderOut:nil];}); }
int ftReduced(void){ @autoreleasepool {return NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion;} }
char *ftFont(char *name) {
    @autoreleasepool {
        NSArray<NSURL *> *fonts=CFBridgingRelease(CTFontManagerCopyAvailableFontURLs());
        for (NSURL *url in fonts) {
            if ([url.lastPathComponent isEqualToString:@"PingFang.ttc"])return strdup(url.fileSystemRepresentation);
        }
        CTFontRef font=CTFontCreateWithName((__bridge CFStringRef)[NSString stringWithUTF8String:name],18,NULL);
        NSURL *url=CFBridgingRelease(CTFontCopyAttribute(font,kCTFontURLAttribute));
        CFRelease(font);
        return url ? strdup(url.fileSystemRepresentation) : NULL;
    }
}
char *ftModel(void){
    @autoreleasepool{
        io_registry_entry_t entry=IORegistryEntryFromPath(kIOMainPortDefault,"IODeviceTree:/product");
        if(!entry)return NULL;
        id data=CFBridgingRelease(IORegistryEntryCreateCFProperty(entry,CFSTR("product-name"),kCFAllocatorDefault,0));
        IOObjectRelease(entry);
        if(![data isKindOfClass:NSData.class])return NULL;
        return strndup([data bytes],[data length]);
    }
}
void ftAlert(char *text){
    @autoreleasepool {
        NSString *s=[NSString stringWithUTF8String:text];
        dispatch_sync(dispatch_get_main_queue(),^{
            NSAlert *a=[NSAlert new]; a.messageText=@"FileTransfer";a.informativeText=s;[a runModal];
        });
    }
}
void ftOpen(char *path,int reveal){
    @autoreleasepool {
        NSURL *url=[NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
        dispatch_async(dispatch_get_main_queue(),^{
            if(reveal)[NSWorkspace.sharedWorkspace activateFileViewerSelectingURLs:@[url]];
            else if(![NSWorkspace.sharedWorkspace openURL:url])sendEvent("open-error",nil);
        });
    }
}
void ftCopy(char *text,size_t length){
    @autoreleasepool {
        NSString *value=[[NSString alloc] initWithBytes:text length:length encoding:NSUTF8StringEncoding];
        dispatch_async(dispatch_get_main_queue(),^{
            NSPasteboard *pb=NSPasteboard.generalPasteboard;
            [pb clearContents];
            sendEvent([pb setString:value forType:NSPasteboardTypeString]?"copied":"copy-error",nil);
        });
    }
}
void ftPrivacy(void){
    dispatch_async(dispatch_get_main_queue(),^{
        NSURL *url=[NSURL URLWithString:@"x-apple.systempreferences:com.apple.preference.security?Privacy_LocalNetwork"];
        if(![NSWorkspace.sharedWorkspace openURL:url])sendEvent("privacy-error",nil);
    });
}
// Keep the browser scoped to the app's own service. No results are collected
// and the app never publishes a service or initiates discovery connections.
void ftProbe(void) {
    dispatch_async(dispatch_get_main_queue(),^{
        NSUInteger token=++generation;
        if(browser){nw_browser_cancel(browser);browser=nil;}
        if (@available(macOS 15.0,*)) {
            nw_browse_descriptor_t d=nw_browse_descriptor_create_bonjour_service("_filetransfer._tcp","local.");
            browser=nw_browser_create(d,nw_parameters_create());
            nw_browser_set_queue(browser,dispatch_get_main_queue());
            nw_browser_set_state_changed_handler(browser, ^(nw_browser_state_t state,nw_error_t error){
                if(token!=generation)return;
                if(state==nw_browser_state_ready)sendEvent("network-ok",nil);
                if(state==nw_browser_state_waiting||state==nw_browser_state_failed){
                    BOOL denied=error&&nw_error_get_error_domain(error)==nw_error_domain_dns&&nw_error_get_error_code(error)==kDNSServiceErr_PolicyDenied;
                    sendEvent(denied?"network-blocked":"network-error",nil);
                }
            });
            nw_browser_start(browser);
        } else {sendEvent("network-ok",nil);}
    });
}
void ftPanel(int kind){
    dispatch_async(dispatch_get_main_queue(),^{
        NSOpenPanel *panel=NSOpenPanel.openPanel;
        panel.canChooseFiles=kind==0;panel.canChooseDirectories=kind!=0;
        panel.canCreateDirectories=kind==2;panel.allowsMultipleSelection=kind!=2;
        panel.resolvesAliases=NO;
        panel.prompt=kind==2?@"选择":@"发送";
        panel.title=kind==2?@"选择接收文件夹":(kind?@"发送文件夹":@"发送文件");
        if(kind==2)panel.directoryURL=[NSFileManager.defaultManager URLsForDirectory:NSDownloadsDirectory inDomains:NSUserDomainMask].firstObject;
        [panel beginSheetModalForWindow:window completionHandler:^(NSModalResponse response){
            NSMutableArray *paths=[NSMutableArray new];
            if(response==NSModalResponseOK)for(NSURL *url in panel.URLs)if(url.fileURL)[paths addObject:url.path];
            sendEvent(kind==2?"directory-chosen":"chosen",paths);
        }];
    });
}
static NSArray *dropPaths(id<NSDraggingInfo> drag){
    NSArray *urls=[drag.draggingPasteboard readObjectsForClasses:@[NSURL.class] options:@{NSPasteboardURLReadingFileURLsOnlyKey:@YES}];
    NSMutableArray *paths=[NSMutableArray new];
    for(NSURL *url in urls)if(url.fileURL)[paths addObject:url.path];
    return paths;
}
@interface FTController:NSObject<NSApplicationDelegate,NSWindowDelegate,NSMenuDelegate,NSDraggingDestination>
@property(strong) id gioDelegate;
@property(strong) NSStatusItem *statusItem;
@end
static FTController *controller;

static void label(NSView *parent,NSString *value,NSColor *color,CGFloat x,CGFloat y,CGFloat width,CGFloat size){
    NSTextField *v=[NSTextField labelWithString:value];
    v.font=[NSFont fontWithName:@"PingFangSC-Medium" size:size] ?: [NSFont systemFontOfSize:size weight:NSFontWeightMedium];v.textColor=color;
    v.frame=NSMakeRect(x,y,width,20);v.lineBreakMode=NSLineBreakByTruncatingMiddle;
    [parent addSubview:v];
}
@implementation FTController
// Forward window lifecycle and input focus messages to Gio.
-(BOOL)respondsToSelector:(SEL)s{return [super respondsToSelector:s]||[self.gioDelegate respondsToSelector:s];}
-(id)forwardingTargetForSelector:(SEL)s{return [self.gioDelegate respondsToSelector:s]?self.gioDelegate:[super forwardingTargetForSelector:s];}
-(NSDragOperation)draggingEntered:(id<NSDraggingInfo>)d{
    return sendEvent("enter",dropPaths(d))?NSDragOperationCopy:NSDragOperationNone;
}
-(NSDragOperation)draggingUpdated:(id<NSDraggingInfo>)d{return sendEvent("over",nil)?NSDragOperationCopy:NSDragOperationNone;}
-(void)draggingExited:(id<NSDraggingInfo>)d{sendEvent("leave",nil);}
-(BOOL)prepareForDragOperation:(id<NSDraggingInfo>)d{return sendEvent("over",nil);}
-(BOOL)performDragOperation:(id<NSDraggingInfo>)d{return sendEvent("drop",dropPaths(d));}
-(BOOL)applicationShouldHandleReopen:(NSApplication *)app hasVisibleWindows:(BOOL)flag{showWindow();return YES;}
-(NSApplicationTerminateReply)applicationShouldTerminate:(NSApplication *)app{
    if(window.attachedSheet){[window endSheet:window.attachedSheet returnCode:NSModalResponseCancel];}
    showWindow();sendEvent("exit",nil);return NSTerminateCancel;
}
-(void)applicationDidBecomeActive:(NSNotification *)n{sendEvent("activated",nil);ftProbe();}
-(void)command:(NSMenuItem *)sender{
    NSString *cmd=sender.representedObject;
    if([cmd isEqual:@"close"]){[window performClose:nil];return;}
    if([cmd isEqual:@"min"]){[window miniaturize:nil];return;}
    if([cmd isEqual:@"quit"]){[NSApp terminate:nil];return;}
    if([cmd isEqual:@"copy"]||[cmd isEqual:@"folder"]){
        char *raw=ftMenuState();
        NSArray *v=[NSJSONSerialization JSONObjectWithData:[NSData dataWithBytes:raw length:strlen(raw)] options:0 error:nil];free(raw);
        if(v.count==5){
            if([cmd isEqual:@"folder"])ftOpen((char *)[v[3] UTF8String],0);
            else ftCopy((char *)[v[0] UTF8String],strlen([v[0] UTF8String]));
        }
        return;
    }
    showWindow();
    if(![cmd isEqual:@"show"])sendEvent(cmd.UTF8String,nil);
}
-(NSMenuItem *)add:(NSMenu *)menu title:(NSString *)title cmd:(NSString *)cmd key:(NSString *)key symbol:(NSString *)symbol {
    NSMenuItem *entry=[[NSMenuItem alloc] initWithTitle:title action:@selector(command:) keyEquivalent:key];
    entry.target=self;entry.representedObject=cmd;
    if(symbol)entry.image=[NSImage imageWithSystemSymbolName:symbol accessibilityDescription:title];
    [menu addItem:entry];return entry;
}
-(void)menuNeedsUpdate:(NSMenu *)menu{
    if(menu!=self.statusItem.menu)return;
    char *raw=ftMenuState();
    NSArray *v=[NSJSONSerialization JSONObjectWithData:[NSData dataWithBytes:raw length:strlen(raw)] options:0 error:nil];free(raw);
    if(v.count!=5)return;
    [menu removeAllItems];
    NSMenuItem *summary=[NSMenuItem new];
    NSView *panel=[[NSView alloc] initWithFrame:NSMakeRect(0,0,310,102)];
    NSImageView *mark=[[NSImageView alloc] initWithFrame:NSMakeRect(19,71,30,16)];
    mark.image=[NSImage imageNamed:@"mark"];[panel addSubview:mark];
    NSColor *cyan=[NSColor colorWithSRGBRed:0.28 green:0.92 blue:0.91 alpha:1];
    NSColor *violet=[NSColor colorWithSRGBRed:0.76 green:0.64 blue:1 alpha:1];
    label(panel,@"FileTransfer",NSColor.labelColor,55,68,133,15);
    label(panel,[@"●  " stringByAppendingString:v[4]],[v[4] isEqual:@"本机就绪"]?NSColor.systemMintColor:NSColor.systemOrangeColor,206,68,101,12);
    label(panel,v[0],NSColor.secondaryLabelColor,20,40,270,13);
    label(panel,[@"↗   " stringByAppendingString:v[1]],cyan,20,9,136,14);
    label(panel,[@"↙   " stringByAppendingString:v[2]],violet,166,9,136,14);
    summary.view=panel;
    [menu addItem:summary];
    [menu addItem:NSMenuItem.separatorItem];
    [self add:menu title:@"显示主窗口" cmd:@"show" key:@"" symbol:@"macwindow"];
    [self add:menu title:@"在 Finder 中打开接收文件夹" cmd:@"folder" key:@"" symbol:@"folder"];
    [self add:menu title:@"复制本机地址" cmd:@"copy" key:@"" symbol:@"doc.on.doc"];
    [self add:menu title:@"设置…" cmd:@"settings" key:@"," symbol:@"gearshape"];
    [menu addItem:NSMenuItem.separatorItem];
    [self add:menu title:@"退出 FileTransfer" cmd:@"quit" key:@"q" symbol:@"power"];
}
-(void)installMenus{
    NSMenu *bar=[NSMenu new];
    NSMenu *app=[[NSMenu alloc] initWithTitle:@"FileTransfer"];
    [bar addItemWithTitle:@"FileTransfer" action:nil keyEquivalent:@""].submenu=app;
    [self add:app title:@"设置…" cmd:@"settings" key:@"," symbol:nil];
    [app addItemWithTitle:@"隐藏 FileTransfer" action:@selector(hide:) keyEquivalent:@"h"];
    [app addItem:NSMenuItem.separatorItem];
    [self add:app title:@"退出 FileTransfer" cmd:@"quit" key:@"q" symbol:nil];
    NSMenu *windows=[[NSMenu alloc] initWithTitle:@"窗口"];
    [bar addItemWithTitle:@"窗口" action:nil keyEquivalent:@""].submenu=windows;
    [self add:windows title:@"显示主窗口" cmd:@"show" key:@"" symbol:nil];
    [self add:windows title:@"最小化" cmd:@"min" key:@"m" symbol:nil];
    [self add:windows title:@"关闭窗口" cmd:@"close" key:@"w" symbol:nil];
    NSApp.mainMenu=bar;
    self.statusItem=[NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength];
    NSImage *icon=[NSImage imageNamed:@"MenuBarTemplate"];
    if(!icon)icon=[NSImage imageWithSystemSymbolName:@"arrow.left.arrow.right" accessibilityDescription:@"FileTransfer"];
    icon.template=YES;icon.size=NSMakeSize(22,22*icon.size.height/MAX(1,icon.size.width));
    self.statusItem.button.image=icon;self.statusItem.button.toolTip=@"FileTransfer";
    self.statusItem.menu=[NSMenu new];
    self.statusItem.menu.font=[NSFont fontWithName:@"PingFangSC-Regular" size:NSFont.systemFontSize] ?: [NSFont menuFontOfSize:0];
    self.statusItem.menu.appearance=[NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];self.statusItem.menu.delegate=self;
    [self menuNeedsUpdate:self.statusItem.menu];
}
@end

void ftInstall(uintptr_t ref) {
    NSView *view=(__bridge NSView *)(void *)ref;
    dispatch_async(dispatch_get_main_queue(),^{
        if(controller||!view.window)return;
        window=view.window;
        controller=[FTController new];controller.gioDelegate=window.delegate;
        window.delegate=controller;
        NSApp.delegate=controller;
        [window registerForDraggedTypes:@[NSPasteboardTypeFileURL]];
        window.appearance=[NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
        window.backgroundColor=[NSColor colorWithRed:0.04 green:0.08 blue:0.15 alpha:1];
        NSRect available=window.screen.visibleFrame;
        CGFloat s=MIN(1.0,MIN(available.size.width/1586,available.size.height/992));
        NSSize size=NSMakeSize(floor(1586*s),floor(992*s));
        window.minSize=size;
        [window setFrame:NSMakeRect(NSMidX(available)-size.width/2,NSMidY(available)-size.height/2,size.width,size.height) display:YES];
        for(NSUInteger type=0;type<=2;type++) [window standardWindowButton:type].hidden=NO;
        [controller installMenus];
        ftProbe();
        sendEvent("activated",nil);
    });
}
