package awsquicksight


// The theme display options for sheets.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetStyleProperty: quicksight.CfnThemePropsMixin.SheetStyleProperty = {
//     background: {
//       color: 'color',
//       gradient: 'gradient',
//     },
//     tile: {
//       backgroundColor: 'backgroundColor',
//       border: {
//         color: 'color',
//         show: false,
//         width: 'width',
//       },
//       borderRadius: 'borderRadius',
//       padding: 'padding',
//     },
//     tileLayout: {
//       gutter: {
//         show: false,
//       },
//       margin: {
//         show: false,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetstyle.html
//
type CfnThemePropsMixin_SheetStyleProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetstyle.html#cfn-quicksight-theme-sheetstyle-background
	//
	Background interface{} `field:"optional" json:"background" yaml:"background"`
	// The display options for tiles.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetstyle.html#cfn-quicksight-theme-sheetstyle-tile
	//
	Tile interface{} `field:"optional" json:"tile" yaml:"tile"`
	// The layout options for tiles.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetstyle.html#cfn-quicksight-theme-sheetstyle-tilelayout
	//
	TileLayout interface{} `field:"optional" json:"tileLayout" yaml:"tileLayout"`
}

