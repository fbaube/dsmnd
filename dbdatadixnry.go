package dsmnd

var DD_RelFP = ColumnSpec{SFT_URLIN.DT(), "relfp", "Rel. path", "Rel.FP (from CLI)"}
var DD_AbsFP = ColumnSpec{SFT_URLIN.DT(), "absfp", "Abs. path", "Absolute filepath"}
var DD_T_Cre = ColumnSpec{SFT_DATIM.DT(), "t_cre", "Cre. time", "Creation date+time"}
var DD_T_Imp = ColumnSpec{SFT_DATIM.DT(), "t_imp", "Imp. time", "DB import date+time"}
var DD_T_Edt = ColumnSpec{SFT_DATIM.DT(), "t_edt", "Edit time", "Last edit date+time"}
var DD_PrntU = ColumnSpec{SFT_UUIDN.DT(), "prntu", "Parent UU", "Parent UUIDv7"}
var DD_PrevU = ColumnSpec{SFT_UUIDN.DT(), "prevu", "Prev UUID", "Prev UUIDv7"}
var DD_NextU = ColumnSpec{SFT_UUIDN.DT(), "nextu", "Next UUID", "Next UUIDv7"}
