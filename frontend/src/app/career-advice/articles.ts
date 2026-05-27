export type CareerArticle = {
  slug: string;
  title: string;
  category: string;
  summary: string;
  readTime: string;
  featured?: boolean;
  sections: Array<{
    heading: string;
    body: string;
  }>;
};

export const careerArticles: CareerArticle[] = [
  {
    slug: "resume-that-passes-screening",
    title: "Build a Resume That Passes Screening",
    category: "Resume",
    readTime: "6 min read",
    featured: true,
    summary: "Turn your resume into a clear evidence trail for recruiters and applicant tracking systems.",
    sections: [
      {
        heading: "Lead with role fit",
        body: "Start with a short headline that names the role you want and the strongest proof you have. A recruiter should understand your target, seniority, and core strengths within a few seconds."
      },
      {
        heading: "Write outcome bullets",
        body: "Use bullets that connect action to business result. Replace task lists with evidence: what you improved, how you measured it, and which tools or methods you used."
      },
      {
        heading: "Keep formatting practical",
        body: "Use simple headings, consistent dates, and searchable text. Avoid image-only resumes, complex tables, and decorative layouts that can break parsing."
      }
    ]
  },
  {
    slug: "interview-preparation-system",
    title: "A Practical Interview Preparation System",
    category: "Interviewing",
    readTime: "7 min read",
    featured: true,
    summary: "Prepare for technical and behavioral interviews with a repeatable research and practice loop.",
    sections: [
      {
        heading: "Map the role",
        body: "Read the job post line by line and group requirements into skills, domain knowledge, and collaboration expectations. Prepare one example for each major requirement."
      },
      {
        heading: "Practice structured stories",
        body: "Use context, action, result, and reflection. The reflection matters because strong candidates explain tradeoffs and what they would do differently next time."
      },
      {
        heading: "Close with useful questions",
        body: "Ask about team priorities, success metrics, onboarding, and decision processes. Good questions help you evaluate the company while showing how you think."
      }
    ]
  },
  {
    slug: "salary-negotiation-with-data",
    title: "Negotiate Salary With Data",
    category: "Compensation",
    readTime: "5 min read",
    summary: "Use market ranges, job scope, and offer structure to negotiate without guesswork.",
    sections: [
      {
        heading: "Anchor on scope",
        body: "Compare the offer to the actual responsibilities, seniority, and impact expected. A title alone is weaker evidence than scope and outcomes."
      },
      {
        heading: "Separate base from total compensation",
        body: "Ask for the complete package: base salary, bonus, equity, benefits, paid time off, remote policy, and review cycle. Negotiate the parts that matter most to you."
      },
      {
        heading: "Make a clear request",
        body: "Use a specific number or range and explain the evidence behind it. Keep the tone collaborative and give the employer a concrete path to say yes."
      }
    ]
  },
  {
    slug: "remote-job-search-playbook",
    title: "Remote Job Search Playbook",
    category: "Job Search",
    readTime: "6 min read",
    summary: "Find remote roles that are actually compatible with your location, schedule, and work style.",
    sections: [
      {
        heading: "Check remote constraints",
        body: "Remote does not always mean work from anywhere. Confirm eligible countries, time zone overlap, employment type, equipment policy, and travel expectations."
      },
      {
        heading: "Show remote signals",
        body: "Highlight written communication, async collaboration, self-management, and examples of shipping work without constant supervision."
      },
      {
        heading: "Evaluate operating rhythm",
        body: "Ask how the team plans work, documents decisions, handles meetings, and supports onboarding. These details predict whether remote work will feel sustainable."
      }
    ]
  },
  {
    slug: "portfolio-that-builds-trust",
    title: "Create a Portfolio That Builds Trust",
    category: "Portfolio",
    readTime: "5 min read",
    summary: "Present projects in a way that makes your judgment, craft, and impact easy to inspect.",
    sections: [
      {
        heading: "Curate fewer projects",
        body: "Choose three to five strong examples instead of a long archive. Each project should show a specific skill, decision, or business outcome."
      },
      {
        heading: "Explain constraints",
        body: "Hiring teams value judgment. Include the problem, constraints, tradeoffs, and your role so reviewers can understand how you made decisions."
      },
      {
        heading: "Make proof accessible",
        body: "Link to live work, repositories, metrics, screenshots, or case studies where possible. Remove dead links and password walls unless you provide access instructions."
      }
    ]
  },
  {
    slug: "communicating-with-recruiters",
    title: "Communicate Clearly With Recruiters",
    category: "Recruiters",
    readTime: "4 min read",
    summary: "Keep recruiter conversations efficient, professional, and easy to move forward.",
    sections: [
      {
        heading: "Reply with the decision data",
        body: "Share your location, work authorization, salary expectations, availability, and strongest relevant experience when it helps the recruiter qualify the match."
      },
      {
        heading: "Follow up with context",
        body: "A concise follow-up should mention the role, the last interaction, and the specific next step you are asking about."
      },
      {
        heading: "Decline cleanly",
        body: "If a role is not a fit, say why briefly and leave the door open when appropriate. Clear declines protect your reputation and save time for both sides."
      }
    ]
  },
  {
    slug: "follow-up-after-applying",
    title: "How to Follow Up After Applying",
    category: "Job Search",
    readTime: "4 min read",
    summary: "Send a professional follow-up that keeps you visible without crossing into pushy territory.",
    sections: [
      {
        heading: "Wait the right amount of time",
        body: "Send your first follow-up five to seven business days after applying or interviewing. Earlier suggests impatience; longer suggests disinterest. Use the timeline the recruiter gave you as your guide."
      },
      {
        heading: "Reference the specific role",
        body: "Name the exact role and date you applied. Recruiters manage many open positions simultaneously. A specific reference makes your message easy to match to a file."
      },
      {
        heading: "Add value, not pressure",
        body: "Briefly restate your strongest fit signal or mention a relevant development since you applied. This keeps the message useful rather than feeling like a nudge for a status update."
      }
    ]
  },
  {
    slug: "common-interview-mistakes",
    title: "Common Interview Mistakes to Avoid",
    category: "Interviewing",
    readTime: "5 min read",
    summary: "Recognize and fix the patterns that quietly sink strong candidates in technical and behavioral interviews.",
    sections: [
      {
        heading: "Answering before understanding the question",
        body: "Rushing to answer signals nervousness, not confidence. Pause to make sure you understand what is being asked. Clarifying a question is professional, not a weakness."
      },
      {
        heading: "Using vague language in behavioral answers",
        body: "Phrases like 'we did' or 'the team handled' make it hard to evaluate your specific contribution. Use 'I' statements and describe your exact actions, decisions, and reasoning."
      },
      {
        heading: "Failing to ask questions",
        body: "Candidates who ask no questions signal low interest or poor preparation. Prepare three to five genuine questions about the team, success criteria, or current challenges. Skip questions whose answers are on the company website."
      }
    ]
  }
];

export const careerCategories = Array.from(new Set(careerArticles.map((article) => article.category)));

export function getCareerArticle(slug: string): CareerArticle | undefined {
  return careerArticles.find((article) => article.slug === slug);
}
