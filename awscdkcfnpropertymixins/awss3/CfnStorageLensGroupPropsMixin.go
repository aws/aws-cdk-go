package awss3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awss3/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::S3::StorageLensGroup` resource creates an S3 Storage Lens group.
//
// A Storage Lens group is a custom grouping of objects that include filters for prefixes, suffixes, object tags, object size, or object age. You can create an S3 Storage Lens group that includes a single filter or multiple filter conditions. To specify multiple filter conditions, you use `AND` or `OR` logical operators. For more information about S3 Storage Lens groups, see [Working with S3 Storage Lens groups](https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-lens-groups-overview.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnStorageLensGroupPropsMixin = new s3.CfnStorageLensGroupPropsMixin({
//     filter: {
//       and: {
//         matchAnyPrefix: ['matchAnyPrefix'],
//         matchAnySuffix: ['matchAnySuffix'],
//         matchAnyTag: [{
//           key: 'key',
//           value: 'value',
//         }],
//         matchObjectAge: {
//           daysGreaterThan: 123,
//           daysLessThan: 123,
//         },
//         matchObjectSize: {
//           bytesGreaterThan: 123,
//           bytesLessThan: 123,
//         },
//       },
//       matchAnyPrefix: ['matchAnyPrefix'],
//       matchAnySuffix: ['matchAnySuffix'],
//       matchAnyTag: [{
//         key: 'key',
//         value: 'value',
//       }],
//       matchObjectAge: {
//         daysGreaterThan: 123,
//         daysLessThan: 123,
//       },
//       matchObjectSize: {
//         bytesGreaterThan: 123,
//         bytesLessThan: 123,
//       },
//       or: {
//         matchAnyPrefix: ['matchAnyPrefix'],
//         matchAnySuffix: ['matchAnySuffix'],
//         matchAnyTag: [{
//           key: 'key',
//           value: 'value',
//         }],
//         matchObjectAge: {
//           daysGreaterThan: 123,
//           daysLessThan: 123,
//         },
//         matchObjectSize: {
//           bytesGreaterThan: 123,
//           bytesLessThan: 123,
//         },
//       },
//     },
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelensgroup.html
//
type CfnStorageLensGroupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStorageLensGroupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStorageLensGroupPropsMixin
type jsiiProxy_CfnStorageLensGroupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStorageLensGroupPropsMixin) Props() *CfnStorageLensGroupMixinProps {
	var returns *CfnStorageLensGroupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStorageLensGroupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::S3::StorageLensGroup`.
func NewCfnStorageLensGroupPropsMixin(props *CfnStorageLensGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStorageLensGroupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStorageLensGroupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStorageLensGroupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensGroupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::S3::StorageLensGroup`.
func NewCfnStorageLensGroupPropsMixin_Override(c CfnStorageLensGroupPropsMixin, props *CfnStorageLensGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensGroupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStorageLensGroupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStorageLensGroupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensGroupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStorageLensGroupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensGroupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStorageLensGroupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStorageLensGroupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

