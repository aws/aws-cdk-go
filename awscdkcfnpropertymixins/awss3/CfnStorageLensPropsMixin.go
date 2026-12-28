package awss3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awss3/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The AWS::S3::StorageLens resource creates an Amazon S3 Storage Lens configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const sses3: any;
//   const cfnStorageLensPropsMixin = new s3.CfnStorageLensPropsMixin({
//     storageLensConfiguration: {
//       accountLevel: {
//         activityMetrics: {
//           isEnabled: false,
//         },
//         advancedCostOptimizationMetrics: {
//           isEnabled: false,
//         },
//         advancedDataProtectionMetrics: {
//           isEnabled: false,
//         },
//         advancedPerformanceMetrics: {
//           isEnabled: false,
//         },
//         bucketLevel: {
//           activityMetrics: {
//             isEnabled: false,
//           },
//           advancedCostOptimizationMetrics: {
//             isEnabled: false,
//           },
//           advancedDataProtectionMetrics: {
//             isEnabled: false,
//           },
//           advancedPerformanceMetrics: {
//             isEnabled: false,
//           },
//           detailedStatusCodesMetrics: {
//             isEnabled: false,
//           },
//           prefixLevel: {
//             storageMetrics: {
//               isEnabled: false,
//               selectionCriteria: {
//                 delimiter: 'delimiter',
//                 maxDepth: 123,
//                 minStorageBytesPercentage: 123,
//               },
//             },
//           },
//         },
//         detailedStatusCodesMetrics: {
//           isEnabled: false,
//         },
//         storageLensGroupLevel: {
//           storageLensGroupSelectionCriteria: {
//             exclude: ['exclude'],
//             include: ['include'],
//           },
//         },
//       },
//       awsOrg: {
//         arn: 'arn',
//       },
//       costAndUsageReportsPublish: {
//         prefixLevel: {
//           isEnabled: false,
//           selectionCriteria: {
//             maxDepth: 123,
//             minDepth: 123,
//           },
//         },
//       },
//       dataExport: {
//         cloudWatchMetrics: {
//           isEnabled: false,
//         },
//         s3BucketDestination: {
//           accountId: 'accountId',
//           arn: 'arn',
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           format: 'format',
//           outputSchemaVersion: 'outputSchemaVersion',
//           prefix: 'prefix',
//         },
//         storageLensTableDestination: {
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           isEnabled: false,
//         },
//       },
//       exclude: {
//         buckets: ['buckets'],
//         regions: ['regions'],
//       },
//       expandedPrefixesDataExport: {
//         s3BucketDestination: {
//           accountId: 'accountId',
//           arn: 'arn',
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           format: 'format',
//           outputSchemaVersion: 'outputSchemaVersion',
//           prefix: 'prefix',
//         },
//         storageLensTableDestination: {
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           isEnabled: false,
//         },
//       },
//       id: 'id',
//       include: {
//         buckets: ['buckets'],
//         regions: ['regions'],
//       },
//       intAccessTiers: {
//         isEnabled: false,
//       },
//       isEnabled: false,
//       prefixDelimiter: 'prefixDelimiter',
//       storageLensArn: 'storageLensArn',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelens.html
//
type CfnStorageLensPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStorageLensMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStorageLensPropsMixin
type jsiiProxy_CfnStorageLensPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStorageLensPropsMixin) Props() *CfnStorageLensMixinProps {
	var returns *CfnStorageLensMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStorageLensPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::S3::StorageLens`.
func NewCfnStorageLensPropsMixin(props *CfnStorageLensMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStorageLensPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStorageLensPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStorageLensPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::S3::StorageLens`.
func NewCfnStorageLensPropsMixin_Override(c CfnStorageLensPropsMixin, props *CfnStorageLensMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStorageLensPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStorageLensPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStorageLensPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStorageLensPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStorageLensPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

