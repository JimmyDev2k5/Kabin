// Process-local AppKit test, with no visible window or global event posting.
#import "../device_darwin.m"
#include <assert.h>
static BOOL live(void){return YES;}
static BOOL revokedBeforePair(void){return NO;}
int main(int argc,char **argv){
    @autoreleasepool{
        [NSApplication sharedApplication];
        KabinDraft *v=[[KabinDraft alloc] initWithFrame:NSMakeRect(0,0,400,100)];
        v.field=[NSTextField wrappingLabelWithString:@""];
        [v addSubview:v.field];
        assert(privatePair(v,1,"","",CGPointZero,revokedBeforePair)==-1 && !v.selected);
        assert(privatePair(v,1,"","",CGPointZero,live)==1);
        if(argc==2&&strcmp(argv[1],"--receive")==0){
            puts("mouseUp");fflush(stdout);
            NSString *expected=@"";
            unsigned scalar;
            while(scanf("%u",&scalar)==1){
                if(scalar<32||scalar>126)return 2;
                NSString *letter=[NSString stringWithFormat:@"%c",scalar];
                expected=[expected stringByAppendingString:letter];
                if(privatePair(v,0,letter.UTF8String,expected.UTF8String,CGPointZero,live)!=1)return 3;
                puts("keyUp");fflush(stdout);
            }
            [v release];
            return 0;
        }
        assert(privatePair(v,0,"Đ","Đ",CGPointZero,live)==1);
        assert(privatePair(v,0,"ỗ","Đỗ",CGPointZero,live)==1);
        assert(privatePair(v,0,"🎉","Đỗ🎉",CGPointZero,live)==1);
        assert(privatePair(v,0,"x","wrong",CGPointZero,live)==0);
        assert(v.released&&!v.held&&!v.nonce);
        [v release];
    }
    return 0;
}
