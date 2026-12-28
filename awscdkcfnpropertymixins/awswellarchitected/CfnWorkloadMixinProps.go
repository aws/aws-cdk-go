package awswellarchitected


// Properties for CfnWorkloadPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wellarchitected as wellarchitected } from '@aws-cdk/cfn-property-mixins';
//   const cfnWorkloadMixinProps: wellarchitected.CfnWorkloadMixinProps = {
//     accountIds: ['accountIds'],
//     architecturalDesign: 'architecturalDesign',
//     awsRegions: ['awsRegions'],
//     description: 'description',
//     discoveryConfig: {
//       trustedAdvisorIntegrationStatus: 'trustedAdvisorIntegrationStatus',
//       workloadResourceDefinition: ['workloadResourceDefinition'],
//     },
//     environment: 'environment',
//     industry: 'industry',
//     industryType: 'industryType',
//     lenses: ['lenses'],
//     nonAwsRegions: ['nonAwsRegions'],
//     notes: 'notes',
//     pillarPriorities: ['pillarPriorities'],
//     profileArns: ['profileArns'],
//     reviewOwner: 'reviewOwner',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     workloadName: 'workloadName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html
//
type CfnWorkloadMixinProps struct {
	// The list of Amazon Web Services account IDs associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-accountids
	//
	AccountIds *[]*string `field:"optional" json:"accountIds" yaml:"accountIds"`
	// The URL of the architectural design for the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-architecturaldesign
	//
	ArchitecturalDesign *string `field:"optional" json:"architecturalDesign" yaml:"architecturalDesign"`
	// The list of Amazon Web Services Regions associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-awsregions
	//
	AwsRegions *[]*string `field:"optional" json:"awsRegions" yaml:"awsRegions"`
	// The description for the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Discovery configuration associated to the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-discoveryconfig
	//
	DiscoveryConfig interface{} `field:"optional" json:"discoveryConfig" yaml:"discoveryConfig"`
	// The environment for the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-environment
	//
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// The industry for the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-industry
	//
	Industry *string `field:"optional" json:"industry" yaml:"industry"`
	// The industry type for the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-industrytype
	//
	IndustryType *string `field:"optional" json:"industryType" yaml:"industryType"`
	// The list of lenses associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-lenses
	//
	Lenses *[]*string `field:"optional" json:"lenses" yaml:"lenses"`
	// The list of non-Amazon Web Services Regions associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-nonawsregions
	//
	NonAwsRegions *[]*string `field:"optional" json:"nonAwsRegions" yaml:"nonAwsRegions"`
	// The notes associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-notes
	//
	Notes *string `field:"optional" json:"notes" yaml:"notes"`
	// The priorities of the pillars, which are used to order items in the improvement plan.
	//
	// Each pillar is represented by its pillar ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-pillarpriorities
	//
	PillarPriorities *[]*string `field:"optional" json:"pillarPriorities" yaml:"pillarPriorities"`
	// The list of profile ARNs associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-profilearns
	//
	ProfileArns *[]*string `field:"optional" json:"profileArns" yaml:"profileArns"`
	// The review owner of the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-reviewowner
	//
	ReviewOwner *string `field:"optional" json:"reviewOwner" yaml:"reviewOwner"`
	// The tags associated with the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-tags
	//
	Tags *[]*CfnWorkloadPropsMixin_TagsItemsProperty `field:"optional" json:"tags" yaml:"tags"`
	// The name of the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-workload.html#cfn-wellarchitected-workload-workloadname
	//
	WorkloadName *string `field:"optional" json:"workloadName" yaml:"workloadName"`
}

