package awsiam


// Options for a service principal.
//
// Example:
//   var pipeline Pipeline
//   var project PipelineProject // shared with other pipelines
//   var sourceOutput Artifact
//
//   connectionArn := "arn:aws:codeconnections:us-east-1:123456789012:connection/12345678-abcd-12ab-34cdef5678gh"
//
//   // Only builds of this project, in its account, can assume the role
//   buildRole := iam.NewRole(this, jsii.String("BuildRole"), &RoleProps{
//   	AssumedBy: iam.NewServicePrincipal(jsii.String("codebuild.amazonaws.com"), &ServicePrincipalOpts{
//   		Conditions: map[string]interface{}{
//   			"StringEquals": map[string]*string{
//   				"aws:SourceAccount": project.env.account,
//   				"aws:SourceArn": project.projectArn,
//   			},
//   		},
//   	}),
//   })
//   // CDK grants the artifact bucket. If the project has its own encryptionKey,
//   // also call key.grantEncryptDecrypt(buildRole).
//
//   account := project.env.Account
//   region := project.env.Region
//
//   // Write the build logs
//   logGroupArn := awscdk.stack_Of(project).FormatArn(&ArnComponents{
//   	Service: jsii.String("logs"),
//   	Account: jsii.String(Account),
//   	Region: jsii.String(Region),
//   	Resource: jsii.String("log-group"),
//   	ArnFormat: awscdk.ArnFormat_COLON_RESOURCE_NAME,
//   	ResourceName: fmt.Sprintf("/aws/codebuild/%v", project.projectName),
//   })
//   buildRole.AddToPrincipalPolicy(iam.NewPolicyStatement(&PolicyStatementProps{
//   	Actions: &[]*string{
//   		jsii.String("logs:CreateLogGroup"),
//   		jsii.String("logs:CreateLogStream"),
//   		jsii.String("logs:PutLogEvents"),
//   	},
//   	Resources: &[]*string{
//   		logGroupArn,
//   		fmt.Sprintf("%v:*", logGroupArn),
//   	},
//   }))
//
//   // Publish test and coverage reports
//   buildRole.AddToPrincipalPolicy(iam.NewPolicyStatement(&PolicyStatementProps{
//   	Actions: &[]*string{
//   		jsii.String("codebuild:CreateReportGroup"),
//   		jsii.String("codebuild:CreateReport"),
//   		jsii.String("codebuild:UpdateReport"),
//   		jsii.String("codebuild:BatchPutTestCases"),
//   		jsii.String("codebuild:BatchPutCodeCoverages"),
//   	},
//   	Resources: &[]*string{
//   		awscdk.*stack_*Of(project).*FormatArn(&ArnComponents{
//   			Service: jsii.String("codebuild"),
//   			Account: jsii.String(*Account),
//   			Region: jsii.String(*Region),
//   			Resource: jsii.String("report-group"),
//   			ResourceName: fmt.Sprintf("%v-*", project.projectName),
//   		}),
//   	},
//   }))
//
//   // Clone only the repository this pipeline builds (needed when the source action sets
//   // codeBuildCloneOutput: true). Use your connection ARN's service prefix for both the
//   // action and the condition key: `codeconnections` here, `codestar-connections` for older
//   // connections.
//   buildRole.AddToPrincipalPolicy(iam.NewPolicyStatement(&PolicyStatementProps{
//   	Actions: &[]*string{
//   		jsii.String("codeconnections:UseConnection"),
//   	},
//   	Resources: &[]*string{
//   		connectionArn,
//   	},
//   	Conditions: map[string]interface{}{
//   		"StringEquals": map[string]*string{
//   			"codeconnections:FullRepositoryId": jsii.String("my-org/my-repo"),
//   		},
//   	},
//   }))
//
//   pipeline.AddStage(&StageOptions{
//   	StageName: jsii.String("Build"),
//   	Actions: &[]IAction{
//   		codepipeline_actions.NewCodeBuildAction(&CodeBuildActionProps{
//   			ActionName: jsii.String("CodeBuild"),
//   			Project: *Project,
//   			Input: sourceOutput,
//   			ServiceRoleOverride: buildRole,
//   		}),
//   	},
//   })
//
type ServicePrincipalOpts struct {
	// Additional conditions to add to the Service Principal.
	// Default: - No conditions.
	//
	Conditions *map[string]interface{} `field:"optional" json:"conditions" yaml:"conditions"`
	// The region in which you want to reference the service.
	//
	// This is only necessary for *cross-region* references to *opt-in* regions. In those
	// cases, the region name needs to be included to reference the correct service principal.
	// In all other cases, the global service principal name is sufficient.
	//
	// This field behaves differently depending on whether the `@aws-cdk/aws-iam:standardizedServicePrincipals`
	// flag is set or not:
	//
	// - If the flag is set, the input service principal is assumed to be of the form `SERVICE.amazonaws.com`.
	//   That value will always be returned, unless the given region is an opt-in region and the service
	//   principal is rendered in a stack in a different region, in which case `SERVICE.REGION.amazonaws.com`
	//   will be rendered. Under this regime, there is no downside to always specifying the region property:
	//   it will be rendered only if necessary.
	// - If the flag is not set, the service principal will resolve to a single principal
	//   whose name comes from the `@aws-cdk/region-info` package, using the region to override
	//   the stack region. If there is no entry for this service principal in the database,, the input
	//   service name is returned literally. This is legacy behavior and is not recommended.
	// Default: - the resolving Stack's region.
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
}

