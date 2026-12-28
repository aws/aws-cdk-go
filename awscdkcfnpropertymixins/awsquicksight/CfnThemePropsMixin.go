package awsquicksight

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsquicksight/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a theme.
//
// A *theme* is set of configuration options for color and layout. Themes apply to analyses and dashboards. For more information, see [Using Themes in AWS Quick](https://docs.aws.amazon.com/quicksight/latest/user/themes-in-quicksight.html) in the *AWS Quick User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnThemePropsMixin = new quicksight.CfnThemePropsMixin({
//     awsAccountId: 'awsAccountId',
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
//     name: 'name',
//     permissions: [{
//       actions: ['actions'],
//       principal: 'principal',
//       resource: 'resource',
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     themeId: 'themeId',
//     versionDescription: 'versionDescription',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-theme.html
//
type CfnThemePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnThemeMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnThemePropsMixin
type jsiiProxy_CfnThemePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnThemePropsMixin) Props() *CfnThemeMixinProps {
	var returns *CfnThemeMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnThemePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::QuickSight::Theme`.
func NewCfnThemePropsMixin(props *CfnThemeMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnThemePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnThemePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnThemePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnThemePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::QuickSight::Theme`.
func NewCfnThemePropsMixin_Override(c CfnThemePropsMixin, props *CfnThemeMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnThemePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnThemePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnThemePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnThemePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnThemePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnThemePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnThemePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnThemePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

