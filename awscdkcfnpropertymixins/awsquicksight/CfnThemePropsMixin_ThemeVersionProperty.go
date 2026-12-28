package awsquicksight


// A version of a theme.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const themeVersionProperty: quicksight.CfnThemePropsMixin.ThemeVersionProperty = {
//     arn: 'arn',
//     baseThemeId: 'baseThemeId',
//     configuration: {
//       dataColorPalette: {
//         colors: ['colors'],
//         emptyFillColor: 'emptyFillColor',
//         minMaxGradient: ['minMaxGradient'],
//       },
//       sheet: {
//         background: {
//           color: 'color',
//           gradient: 'gradient',
//         },
//         tile: {
//           backgroundColor: 'backgroundColor',
//           border: {
//             color: 'color',
//             show: false,
//             width: 'width',
//           },
//           borderRadius: 'borderRadius',
//           padding: 'padding',
//         },
//         tileLayout: {
//           gutter: {
//             show: false,
//           },
//           margin: {
//             show: false,
//           },
//         },
//       },
//       typography: {
//         axisLabelFontConfiguration: {
//           fontColor: 'fontColor',
//           fontDecoration: 'fontDecoration',
//           fontFamily: 'fontFamily',
//           fontSize: {
//             absolute: 'absolute',
//           },
//           fontStyle: 'fontStyle',
//           fontWeight: {
//             name: 'name',
//           },
//         },
//         axisTitleFontConfiguration: {
//           fontColor: 'fontColor',
//           fontDecoration: 'fontDecoration',
//           fontFamily: 'fontFamily',
//           fontSize: {
//             absolute: 'absolute',
//           },
//           fontStyle: 'fontStyle',
//           fontWeight: {
//             name: 'name',
//           },
//         },
//         dataLabelFontConfiguration: {
//           fontColor: 'fontColor',
//           fontDecoration: 'fontDecoration',
//           fontFamily: 'fontFamily',
//           fontSize: {
//             absolute: 'absolute',
//           },
//           fontStyle: 'fontStyle',
//           fontWeight: {
//             name: 'name',
//           },
//         },
//         fontFamilies: [{
//           fontFamily: 'fontFamily',
//         }],
//         legendTitleFontConfiguration: {
//           fontColor: 'fontColor',
//           fontDecoration: 'fontDecoration',
//           fontFamily: 'fontFamily',
//           fontSize: {
//             absolute: 'absolute',
//           },
//           fontStyle: 'fontStyle',
//           fontWeight: {
//             name: 'name',
//           },
//         },
//         legendValueFontConfiguration: {
//           fontColor: 'fontColor',
//           fontDecoration: 'fontDecoration',
//           fontFamily: 'fontFamily',
//           fontSize: {
//             absolute: 'absolute',
//           },
//           fontStyle: 'fontStyle',
//           fontWeight: {
//             name: 'name',
//           },
//         },
//         visualSubtitleFontConfiguration: {
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           textAlignment: 'textAlignment',
//           textTransform: 'textTransform',
//         },
//         visualTitleFontConfiguration: {
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           textAlignment: 'textAlignment',
//           textTransform: 'textTransform',
//         },
//       },
//       uiColorPalette: {
//         accent: 'accent',
//         accentForeground: 'accentForeground',
//         danger: 'danger',
//         dangerForeground: 'dangerForeground',
//         dimension: 'dimension',
//         dimensionForeground: 'dimensionForeground',
//         measure: 'measure',
//         measureForeground: 'measureForeground',
//         primaryBackground: 'primaryBackground',
//         primaryForeground: 'primaryForeground',
//         secondaryBackground: 'secondaryBackground',
//         secondaryForeground: 'secondaryForeground',
//         success: 'success',
//         successForeground: 'successForeground',
//         warning: 'warning',
//         warningForeground: 'warningForeground',
//       },
//     },
//     createdTime: 'createdTime',
//     description: 'description',
//     errors: [{
//       message: 'message',
//       type: 'type',
//     }],
//     status: 'status',
//     versionNumber: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html
//
type CfnThemePropsMixin_ThemeVersionProperty struct {
	// The Amazon Resource Name (ARN) of the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
	// The Quick Sight-defined ID of the theme that a custom theme inherits from.
	//
	// All themes initially inherit from a default Quick Sight theme.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-basethemeid
	//
	BaseThemeId *string `field:"optional" json:"baseThemeId" yaml:"baseThemeId"`
	// The theme configuration, which contains all the theme display properties.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// The date and time that this theme version was created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-createdtime
	//
	CreatedTime *string `field:"optional" json:"createdTime" yaml:"createdTime"`
	// The description of the theme.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Errors associated with the theme.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-errors
	//
	Errors interface{} `field:"optional" json:"errors" yaml:"errors"`
	// The status of the theme version.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// The version number of the theme.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeversion.html#cfn-quicksight-theme-themeversion-versionnumber
	//
	VersionNumber *float64 `field:"optional" json:"versionNumber" yaml:"versionNumber"`
}

