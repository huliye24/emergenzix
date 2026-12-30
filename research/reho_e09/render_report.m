function render_report(out,filename,headline,intro,terms,flags,v,foot)
% Headless MATLAB PDF text may substitute # for CJK glyphs. Draw the report
% with the installed Java CJK font, then embed the page at 300+ dpi.
image=java.awt.image.BufferedImage(2480,3030,1);
g=image.createGraphics();
g.setRenderingHint(java.awt.RenderingHints.KEY_TEXT_ANTIALIASING,java.awt.RenderingHints.VALUE_TEXT_ANTIALIAS_ON);
g.setColor(java.awt.Color.WHITE);g.fillRect(0,0,2480,3030);
g.setColor(java.awt.Color(0.04,0.34,0.41));g.fillRect(128,165,24,135);
put(g,194,254,headline,63,1);
for j=1:7,put(g,148,385+127*j,intro{j},43,0),end
g.setColor(java.awt.Color(.93,.96,.98));g.fillRect(115,1390,2240,512);
for j=1:3
    ix=2+(v(j,5)>0)-(v(j,6)<0);
    y=1380+153*j;
    put(g,175,y,terms{j},48,1);
    put(g,790,y,sprintf('%+.5f',v(j,4)),49,1);
    put(g,1170,y,sprintf('[ %+.5f , %+.5f ]',v(j,5:6)),42,0);
    put(g,2010,y,flags{ix},43,1);
end
for j=1:6,put(g,148,1980+j*124,foot{j},42,0),end
g.dispose();
png=fullfile(out,[filename(1:end-4) '.png']);
javax.imageio.ImageIO.write(image,'png',java.io.File(png));
f=figure('Visible','off','Color','white','Units','points','Position',[0 0 595 727]);
ax=axes(f,'Position',[0 0 1 1]);
imagesc(ax,imread(png));axis(ax,'image');axis(ax,'off');
exportgraphics(ax,fullfile(out,filename),'ContentType','vector','Resolution',300);
close(f)
end
function put(g,x,y,s,sz,weight)
font=java.awt.Font('Noto Sans CJK SC',weight,sz);
assert(font.canDisplay(int32(27743)),'CJK font unavailable')
while g.getFontMetrics(font).stringWidth(s)>2320-x && sz>30
    sz=sz-1; font=java.awt.Font('Noto Sans CJK SC',weight,sz);
end
g.setFont(font);
g.setColor(java.awt.Color(.07,.16,.24));
g.drawString(s,int32(x),int32(y));
end
