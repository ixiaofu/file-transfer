package com.lywildcard.filetransfer;

import android.animation.ValueAnimator;
import android.content.Context;
import android.graphics.*;
import android.view.View;

/** Canvas counterpart of mac/motion_darwin.go. Coordinates are scaled from the 1586-wide stage. */
final class TransferMotion extends View {
    static final int CYAN=0xff48ebe8, VIOLET=0xffc2a2ff, LIGHT=0xfff4f8ff, GREEN=0xff59e6ad;
    static final int HERO=0, DETAIL=1, BAR=2, ICON=3, HALO=4, BURST=5;
    static final double TAU=2*Math.PI;
    final int kind;
    final Paint paint=new Paint(Paint.ANTI_ALIAS_FLAG | Paint.FILTER_BITMAP_FLAG);
    final Path path=new Path();
    final float dp;
    LinearGradient feather;
    final Paint mask=new Paint();
    boolean sending,receiving,active,other;
    int color;
    long finished;
    View anchor;
    boolean end;
    final int[] location=new int[2];
    float progress;
    Bitmap bitmap;

    TransferMotion(Context context,int kind){
        super(context);
        this.kind=kind;
        dp=getResources().getDisplayMetrics().density;
        setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
    }
    static float pulse(long ms){return (float)(.5-.5*Math.cos(TAU*(ms%1500)/1500));}
    void dot(Canvas c,float x,float y,float r,int tint,double alpha){
        paint.setColor(tint);
        paint.setAlpha((int)alpha);
        c.drawCircle(x,y,r,paint);
    }
    void gradient(float x1,float x2,int tone,int alpha){
        int rgb=tone&0xffffff;
        paint.setShader(new LinearGradient(x1,0,x2,0,rgb,rgb|(alpha<<24),Shader.TileMode.CLAMP));
        paint.setAlpha(255);
    }
    void stream(Canvas c,boolean send,long ms,boolean reduced){
        float w=getWidth(),h=getHeight(),dir=send?1:-1;
        boolean detail=kind==DETAIL;
        float span=w*(detail?846:874)/1586, start=(w-span)/2;
        float unit=Math.min(.83f,Math.max(.46f,w/dp/1050))*dp;
        float mid=h*(detail?173/328f:other?190/338f:172/338f);
        float center=mid-(sending&&receiving?dir*7*unit:0);
        int tone=send?CYAN:VIOLET, period=send?1550:2000;
        double phase=(ms%period)/(double)period;
        if(!send)phase=1-phase;
        float ax=detail||other?w/2:w*(send?628:957)/1586;
        float ay=mid-(detail?17:other?27:23)*unit;
        if(!reduced)ax+=((float)phase-.5f)*24*unit;
        else dot(c,ax,ay,18*unit,tone,16+40*pulse(ms));
        c.save();
        c.translate(ax,ay);c.scale(dir*1.5f*unit,1.5f*unit);
        path.rewind();
        for(int x=-6;x<=1;x+=7){
            path.moveTo(x,-5);path.lineTo(x+5,0);path.lineTo(x,5);
        }
        paint.setColor(tone);paint.setStyle(Paint.Style.STROKE);paint.setStrokeWidth(2.1f);
        paint.setStrokeJoin(Paint.Join.ROUND);paint.setStrokeCap(Paint.Cap.ROUND);
        c.drawPath(path,paint);c.restore();paint.setStyle(Paint.Style.FILL);
        for(int i=0;i<5;i++){
            double q=((i+.5)/5+(reduced?0:phase))%1;
            float x=start+(float)q*span,y=center-(float)Math.cos(TAU*q)*24*unit;
            // Trace the preceding part of the wave, including at the wrap boundary.
            double length=Math.min(.148,send?q:1-q);
            double intensity=reduced?.52+.48*(.5-.5*Math.cos(TAU*phase)):1;
            double fade=Math.min(1,Math.min(q,1-q)*18)*intensity;
            if(length<=0||fade<=0)continue;
            for(int j=0;j<=SAMPLES;j++){
                double t=q-dir*length*j/SAMPLES;
                spineX[j]=start+(float)t*span;
                spineY[j]=center-(float)Math.cos(TAU*t)*24*unit;
            }
            ribbon(c,9*unit,tone,52*fade);
            ribbon(c,4.2f*unit,tone,248*fade);
            ribbon(c,1.65f*unit,LIGHT,245*fade);
            dot(c,x,y,10*unit,tone,21*fade);
            dot(c,x,y,6*unit,tone,66*fade);
            dot(c,x,y,4*unit,tone,255*fade);
            paint.setColor(LIGHT);paint.setAlpha((int)(255*fade));
            c.drawRoundRect(x-3*unit,y-2*unit,x+3*unit,y+2*unit,2*unit,2*unit,paint);
        }
    }
    private static final int SAMPLES=14;
    private final float[] spineX=new float[SAMPLES+1],spineY=new float[SAMPLES+1];
    private void ribbon(Canvas c,float radius,int tone,double alpha){
        path.rewind();path.moveTo(spineX[SAMPLES],spineY[SAMPLES]);
        for(int i=SAMPLES-1;i>=0;i--)
            path.lineTo(spineX[i],spineY[i]-radius*(SAMPLES-i)/SAMPLES);
        for(int i=0;i<=SAMPLES;i++)
            path.lineTo(spineX[i],spineY[i]+radius*(SAMPLES-i)/SAMPLES);
        path.close();
        gradient(spineX[SAMPLES],spineX[0],tone,(int)alpha);
        c.drawPath(path,paint);
        paint.setShader(null);
    }
    void bar(Canvas c,float w,float y,long ms,boolean reduced){
        float s=.75f*dp,n=w*Math.max(0,Math.min(1,progress));
        paint.setColor(0xff314762);
        c.drawRoundRect(0,y-4*s,w,y+4*s,4*s,4*s,paint);
        if(n<=0)return;
        paint.setColor(color);
        c.drawRoundRect(0,y-4*s,n,y+4*s,4*s,4*s,paint);
        if(!active||n>=w)return;
        if(!reduced&&n>12*s){
            float span=Math.min(64*s,n/2),head=(n+span)*(ms%1500)/1500;
            path.rewind();path.addRoundRect(0,y-4*s,n,y+4*s,4*s,4*s,Path.Direction.CW);
            c.save();c.clipPath(path);
            gradient(head-span,head,LIGHT,160);
            c.drawRect(head-span,y-4*s,head,y+4*s,paint);
            paint.setShader(null);c.restore();
        }
        if(n>=8*s){
            float a=pulse(ms);
            dot(c,n-4*s,y,7*s,color,20+70*a);dot(c,n-4*s,y,3*s,LIGHT,100+155*a);
        }
    }
    void burst(Canvas c,float x,float y,float t,boolean reduced){
        float s=.65f*dp;
        if(reduced){dot(c,x,y,16*s,GREEN,75*(1-t/.6));return;}
        for(int i=0;i<8;i++){
            double angle=i*TAU/8;
            float radius=(9+t*34)*s;
            dot(c,x+radius*(float)Math.cos(angle),y+radius*(float)Math.sin(angle),Math.max(1,3-t*4)*s,GREEN,255);
        }
    }
    @Override protected void onSizeChanged(int w,int h,int oldW,int oldH){
        if((kind==HERO||kind==DETAIL)&&h>0){
            // Feather the wave alone. Keep the arrows and particles at full contrast.
            feather=new LinearGradient(0,0,0,h,new int[]{0,0xff000000,0xff000000,0},
                new float[]{0,.33f,.67f,1},Shader.TileMode.CLAMP);
            mask.setShader(feather);mask.setBlendMode(BlendMode.DST_IN);
        }
    }
    @Override protected void onDraw(Canvas c){
        long now=System.currentTimeMillis();
        if(kind==BURST&&anchor!=null){
            // The ScrollView restores its offset after layout. Resolve the actual
            // anchor each frame, including the initial toolbar and status insets.
            if(!anchor.isAttachedToWindow()||!anchor.isShown())return;
            ((View)getParent()).getLocationInWindow(location);
            int x=location[0],y=location[1];
            anchor.getLocationInWindow(location);
            setX(location[0]-x+(end?anchor.getWidth()-3*dp:anchor.getWidth()/2f)-getWidth()/2f);
            setY(location[1]-y+anchor.getHeight()/2f-getHeight()/2f);
        }
        drawFrame(c,now,!ValueAnimator.areAnimatorsEnabled());
        if(active||sending||receiving||(kind==HALO&&ValueAnimator.areAnimatorsEnabled())||
            (finished>0&&now>=finished&&now-finished<600))postInvalidateOnAnimation();
    }
    void drawFrame(Canvas c,long ms,boolean reduced){
        float w=getWidth(),h=getHeight(),y=h/2;
        if(kind==BURST){
            if(finished>0&&ms>=finished&&ms-finished<600)burst(c,w/2,y,(ms-finished)/1000f,reduced);
            return;
        }
        if(kind==HERO||kind==DETAIL){
            if(bitmap!=null){
                c.saveLayer(0,0,w,h,null);
                paint.setAlpha(kind==DETAIL?165:sending||receiving?255:160);
                c.drawBitmap(bitmap,null,new RectF(0,0,w,h),paint);
                c.drawRect(0,0,w,h,mask);c.restore();
            }
            if(sending)stream(c,true,ms,reduced);
            if(receiving)stream(c,false,ms,reduced);
            return;
        }
        if(kind==HALO){
            paint.setAlpha(reduced?255:(int)(255*(.79+.2*Math.sin(TAU*(ms%3000)/3000))));
            if(bitmap!=null)c.drawBitmap(bitmap,null,new RectF(0,0,w,h),paint);
            return;
        }
        if(kind==BAR)bar(c,w,y,ms,reduced);
        if(kind==ICON){
            if(active)dot(c,w/2,y,w/2,color,16+40*pulse(ms));
            paint.setAlpha(255);
            if(bitmap!=null)c.drawBitmap(bitmap,null,new RectF(w*.14f,h*.14f,w*.86f,h*.86f),paint);
        }

    }
}
