package awsquicksight


// The theme configuration.
//
// This configuration contains all of the display properties for a theme.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const themeConfigurationProperty: quicksight.CfnThemePropsMixin.ThemeConfigurationProperty = {
//     dataColorPalette: {
//       colors: ['colors'],
//       emptyFillColor: 'emptyFillColor',
//       minMaxGradient: ['minMaxGradient'],
//     },
//     sheet: {
//       background: {
//         color: 'color',
//         gradient: 'gradient',
//       },
//       tile: {
//         backgroundColor: 'backgroundColor',
//         border: {
//           color: 'color',
//           show: false,
//           width: 'width',
//         },
//         borderRadius: 'borderRadius',
//         padding: 'padding',
//       },
//       tileLayout: {
//         gutter: {
//           show: false,
//         },
//         margin: {
//           show: false,
//         },
//       },
//     },
//     typography: {
//       axisLabelFontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       axisTitleFontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       dataLabelFontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       fontFamilies: [{
//         fontFamily: 'fontFamily',
//       }],
//       legendTitleFontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       legendValueFontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       visualSubtitleFontConfiguration: {
//         fontConfiguration: {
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
//         textAlignment: 'textAlignment',
//         textTransform: 'textTransform',
//       },
//       visualTitleFontConfiguration: {
//         fontConfiguration: {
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
//         textAlignment: 'textAlignment',
//         textTransform: 'textTransform',
//       },
//     },
//     uiColorPalette: {
//       accent: 'accent',
//       accentForeground: 'accentForeground',
//       danger: 'danger',
//       dangerForeground: 'dangerForeground',
//       dimension: 'dimension',
//       dimensionForeground: 'dimensionForeground',
//       measure: 'measure',
//       measureForeground: 'measureForeground',
//       primaryBackground: 'primaryBackground',
//       primaryForeground: 'primaryForeground',
//       secondaryBackground: 'secondaryBackground',
//       secondaryForeground: 'secondaryForeground',
//       success: 'success',
//       successForeground: 'successForeground',
//       warning: 'warning',
//       warningForeground: 'warningForeground',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeconfiguration.html
//
type CfnThemePropsMixin_ThemeConfigurationProperty struct {
	// Color properties that apply to chart data colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeconfiguration.html#cfn-quicksight-theme-themeconfiguration-datacolorpalette
	//
	DataColorPalette interface{} `field:"optional" json:"dataColorPalette" yaml:"dataColorPalette"`
	// Display options related to sheets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeconfiguration.html#cfn-quicksight-theme-themeconfiguration-sheet
	//
	Sheet interface{} `field:"optional" json:"sheet" yaml:"sheet"`
	// Determines the typography options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeconfiguration.html#cfn-quicksight-theme-themeconfiguration-typography
	//
	Typography interface{} `field:"optional" json:"typography" yaml:"typography"`
	// Color properties that apply to the UI and to charts, excluding the colors that apply to data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeconfiguration.html#cfn-quicksight-theme-themeconfiguration-uicolorpalette
	//
	UiColorPalette interface{} `field:"optional" json:"uiColorPalette" yaml:"uiColorPalette"`
}

