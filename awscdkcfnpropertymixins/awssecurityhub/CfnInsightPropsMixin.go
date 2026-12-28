package awssecurityhub

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssecurityhub/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SecurityHub::Insight` resource creates a custom insight in AWS Security Hub CSPM .
//
// An insight is a collection of findings that relate to a security issue that requires attention or remediation. For more information, see [Insights in AWS Security Hub CSPM](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-insights.html) in the *AWS Security Hub CSPM User Guide* .
//
// Tags aren't supported for this resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnInsightPropsMixin = new securityhub.CfnInsightPropsMixin({
//     filters: {
//       awsAccountId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       awsAccountName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       companyName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceAssociatedStandardsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceSecurityControlId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceSecurityControlParametersName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceSecurityControlParametersValue: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       confidence: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       createdAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       criticality: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       description: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       findingProviderFieldsConfidence: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       findingProviderFieldsCriticality: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       findingProviderFieldsRelatedFindingsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       findingProviderFieldsRelatedFindingsProductArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       findingProviderFieldsSeverityLabel: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       findingProviderFieldsSeverityOriginal: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       findingProviderFieldsTypes: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       firstObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       generatorId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       id: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       keyword: [{
//         value: 'value',
//       }],
//       lastObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       malwareName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       malwarePath: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       malwareState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       malwareType: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       networkDestinationDomain: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       networkDestinationIpV4: [{
//         cidr: 'cidr',
//       }],
//       networkDestinationIpV6: [{
//         cidr: 'cidr',
//       }],
//       networkDestinationPort: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       networkDirection: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       networkProtocol: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       networkSourceDomain: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       networkSourceIpV4: [{
//         cidr: 'cidr',
//       }],
//       networkSourceIpV6: [{
//         cidr: 'cidr',
//       }],
//       networkSourceMac: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       networkSourcePort: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       noteText: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       noteUpdatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       noteUpdatedBy: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       processLaunchedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       processName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       processParentPid: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       processPath: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       processPid: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       processTerminatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       productArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       productFields: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       productName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       recommendationText: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       recordState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       region: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       relatedFindingsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       relatedFindingsProductArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceApplicationArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceApplicationName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsEc2InstanceIamInstanceProfileArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsEc2InstanceImageId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsEc2InstanceIpV4Addresses: [{
//         cidr: 'cidr',
//       }],
//       resourceAwsEc2InstanceIpV6Addresses: [{
//         cidr: 'cidr',
//       }],
//       resourceAwsEc2InstanceKeyName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsEc2InstanceLaunchedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       resourceAwsEc2InstanceSubnetId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsEc2InstanceType: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsEc2InstanceVpcId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsIamAccessKeyCreatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       resourceAwsIamAccessKeyPrincipalName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsIamAccessKeyStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsIamAccessKeyUserName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsIamUserUserName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsS3BucketOwnerId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceAwsS3BucketOwnerName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceContainerImageId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceContainerImageName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceContainerLaunchedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       resourceContainerName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceDetailsOther: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       resourceId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourcePartition: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceRegion: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceTags: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       resourceType: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       sample: [{
//         value: false,
//       }],
//       severityLabel: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       severityNormalized: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       severityProduct: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       sourceUrl: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       threatIntelIndicatorCategory: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       threatIntelIndicatorLastObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       threatIntelIndicatorSource: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       threatIntelIndicatorSourceUrl: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       threatIntelIndicatorType: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       threatIntelIndicatorValue: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       title: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       type: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       updatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       userDefinedFields: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       verificationState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       vulnerabilitiesExploitAvailable: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       vulnerabilitiesFixAvailable: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       workflowState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       workflowStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//     },
//     groupByAttribute: 'groupByAttribute',
//     name: 'name',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-insight.html
//
type CfnInsightPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnInsightMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnInsightPropsMixin
type jsiiProxy_CfnInsightPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnInsightPropsMixin) Props() *CfnInsightMixinProps {
	var returns *CfnInsightMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnInsightPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SecurityHub::Insight`.
func NewCfnInsightPropsMixin(props *CfnInsightMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnInsightPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnInsightPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnInsightPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnInsightPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SecurityHub::Insight`.
func NewCfnInsightPropsMixin_Override(c CfnInsightPropsMixin, props *CfnInsightMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnInsightPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnInsightPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnInsightPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnInsightPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnInsightPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnInsightPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnInsightPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnInsightPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

