-- Tags are stored by value on articles. Never discard an operator-edited label.
DELETE FROM p_managed_label WHERE scope='article_tag' AND code='interview' AND name='个人专访'
 AND revision=1 AND english='Interviews' AND sort=10 AND active;
